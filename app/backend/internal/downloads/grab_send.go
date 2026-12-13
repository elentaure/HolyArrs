package downloads

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// send hands a Release to one Downloader and returns its id there. own is false for a torrent
// another app added (same info hash, not in HolyArrs's category), which HolyArrs never changes.
func (m *Manager) send(ctx context.Context, d domain.Downloader, rel domain.Release, slotID int64, hash string, stopped bool) (ext string, own bool, err error) {
	settled := false
	a, err := m.claimAttempt(ctx, d, rel.ID, slotID)
	if err != nil {
		return "", false, err
	}
	if a != nil {
		if a.State == "resolved" {
			return a.marker, true, nil
		}
		d.Category = a.category
		defer func() {
			if err == nil || settled {
				return // Grab resolves it atomically with the Download row; a settled one is closed.
			}
			if !a.created || errors.Is(err, ErrUncertain) {
				err = errors.Join(ErrUncertain, err)
				return
			}
			// A definite refusal before the append may be retried. A failed cleanup is
			// treated conservatively: keep the intent and suppress failover.
			cleanupErr := m.resolveAttempt(ctx, a.ID)
			if cleanupErr != nil {
				err = errors.Join(ErrUncertain, err, cleanupErr)
			}
		}()
	}
	e, err := m.engine(ctx, d)
	if err != nil {
		return "", false, fmt.Errorf("%s: %w", d.Name, err)
	}
	// A job found again is taken as this Release only when no other Download row
	// still holds its id; a torrent whose old row is over may be sent again.
	skip, err := sendSkip(ctx, m.Store.Read(), d.ID, rel.ID, slotID, d.Protocol == "torrent")
	if err != nil {
		return "", false, err
	}
	if a != nil && !a.created {
		// A recovery is only a lookup. It needs neither the original Source nor a
		// send-spacing reservation, and may never fetch or append.
		ext, err = e.Add(ctx, AddRequest{Name: rel.Name, Category: a.category, Skip: skip, AttemptMarker: a.marker, InfoHash: a.expectedID, ReconcileOnly: true})
		if err != nil {
			if unreachable(err) {
				m.downloaderFailed(ctx, d, err)
			}
			if errors.Is(err, ErrNotArrived) && m.attemptOld(a) {
				// The Downloader answered and still has no such job long after the send:
				// it never arrived. Close the record so the Release can be sent again.
				if rerr := m.resolveAttempt(ctx, a.ID); rerr != nil {
					return "", false, errors.Join(ErrUncertain, err, rerr)
				}
				settled = true
				log.Printf("downloads: warning: %q never arrived in %s (not in its queue or history after %s); it will be sent again", rel.Name, d.Name, notArrivedGrace)
				return "", false, fmt.Errorf("%s does not have it in its queue or history, so the send never arrived", d.Name)
			}
			log.Printf("downloads: warning: could not confirm %q in %s: %s", rel.Name, d.Name, firstLine(err.Error()))
			return "", false, err
		}
		if ext == "" {
			return "", false, ErrUncertain
		}
		m.downloaderOK(ctx, d)
		return ext, true, nil
	}
	if hash != "" {
		if skip[hash] {
			return "", false, errors.New("the torrent belongs to another download")
		}
		if j, err := e.Get(ctx, hash); err == nil {
			if skip[j.ID] || (d.Adapter == "transmission" || d.Adapter == "deluge" || d.Adapter == "rtorrent" || d.Adapter == "aria2") && !sameCategory(j.Category, d.Category) {
				return "", false, errors.New("the torrent belongs to another download or category")
			}
			if hiddenItem(d, j) {
				return "", false, ErrOutsideTorrent
			}
			if j.ID != "" {
				hash = j.ID
			}
			return hash, d.Category != "" && sameCategory(j.Category, d.Category), nil
		}
	}
	link := rel.LinkRef
	if m.Link != nil {
		if link, err = m.Link(ctx, rel); err != nil {
			return "", false, err
		}
	}
	var src domain.Source
	if err := database.Get(ctx, m.Store.Read(), "sources", rel.SourceID, &src); err != nil {
		return "", false, errors.New("the Release's Source could not be read")
	}
	allowLocal := src.AllowLocal
	var hdr http.Header
	if m.SourceHeader != nil {
		h, err := m.SourceHeader(ctx, src)
		if err != nil {
			return "", false, err
		}
		hdr = sourceHeaderFor(src.URL, link, h)
	}
	fromPlugin := strings.HasPrefix(src.URL, "plugin://")
	if d.Adapter == "transmission" || d.Adapter == "deluge" || d.Adapter == "rtorrent" || d.Adapter == "aria2" || d.Adapter == "nzbget" {
		if !strings.HasPrefix(link, "magnet:") && (src.ProxyURL != "" || fromPlugin) {
			return "", false, errors.New("this Downloader cannot yet fetch Release files through a Source proxy")
		}
	}
	if link, err = grabLinkAllowed(d.Adapter, link, allowLocal); err != nil {
		return "", false, err
	}
	// qBittorrent and SABnzbd would fetch a link themselves from inside the home
	// network, where a name leading home is never checked. Without local network
	// access HolyArrs fetches the file and hands it over; a link that redirects to a
	// magnet sends the magnet. A Source with a proxy is fetched through it, with the
	// same checks. A qBittorrent Release with no info hash at all (an http link to a
	// .torrent, as private sites through Jackett or Prowlarr give) is fetched the
	// same way, even from a local Source: the hash comes from the file, so the
	// download can be followed.
	var file []byte
	noHash := (d.Adapter == "qbittorrent" || d.Adapter == "builtin") && hash == "" && linkHash(link) == ""
	// With local network access only the Source's own address may be on the
	// home network, so a link elsewhere is read here too, under that rule.
	otherHost := allowLocal && sourceLocalHost(link, true) != sourceLocalHost(src.URL, true)
	if (d.Adapter == "qbittorrent" || d.Adapter == "sabnzbd") && (!allowLocal || noHash || hdr != nil || otherHost) && !strings.HasPrefix(link, "magnet:") ||
		(d.Adapter == "builtin" || PluginAdapter(d.Adapter) || fromPlugin) && !strings.HasPrefix(link, "magnet:") {
		// A plugin download client gets the file, never the Source's link.
		var rt http.RoundTripper
		if src.ProxyURL != "" || fromPlugin {
			// A plugin source's file comes only through that plugin.
			if m.SourceTransport == nil {
				return "", false, errors.New("this Downloader cannot yet fetch Release files through a Source proxy")
			}
			if rt, err = m.SourceTransport(ctx, src); err != nil {
				return "", false, err
			}
		}
		limit := addFetchMax
		if d.Adapter == "sabnzbd" {
			limit = sabMaxNZB
		}
		var magnet string
		if file, magnet, err = fetchGrabLinkHeader(ctx, link, limit, rt, sourceLocalHost(src.URL, allowLocal), hdr); err == nil && magnet != "" {
			link, _, err = safeMagnet(magnet, allowLocal)
		}
		if err != nil {
			return "", false, err
		}
		if d.Adapter == "sabnzbd" && file != nil {
			file = gunzipNZB(file, limit)
			warn, err := checkNZB(file)
			if err != nil {
				log.Printf("downloads: warning: %s answered %q with %d bytes that are not an NZB: %s", src.Name, rel.Name, len(file), nzbSnippet(file))
				return "", false, err
			}
			if warn != "" {
				if fixed, ok := repairNZB(file); ok {
					file = fixed
					log.Printf("downloads: %q from %s had a bare \"&\" (%s); sending it with that mended", rel.Name, src.Name, warn)
				} else {
					log.Printf("downloads: warning: %q from %s: %s; sending it to SABnzbd anyway", rel.Name, src.Name, warn)
				}
			}
		}
	}
	// Prowlarr and Jackett answer magnet-only sites with a redirect to a magnet,
	// which Transmission, Deluge, rTorrent, aria2 and some qBittorrent stand-ins cannot follow. A
	// torrent link not read above (a home Source whose Release has a hash) is read
	// here and the magnet or file is sent; if that fails the link is sent as before.
	torrentAdapter := d.Adapter == "transmission" || d.Adapter == "deluge" || d.Adapter == "rtorrent" || d.Adapter == "aria2" || d.Adapter == "qbittorrent" && src.ProxyURL == ""
	if torrentAdapter && file == nil && !strings.HasPrefix(link, "magnet:") {
		if link, file, err = prefetchTorrentHeader(ctx, link, allowLocal, sourceLocalHost(src.URL, allowLocal), hdr); err != nil {
			return "", false, err
		}
		if hdr != nil && file == nil && !strings.HasPrefix(link, "magnet:") {
			// The Downloader has no cookie, so the bare link would fail there.
			return "", false, errors.New("the Release file could not be read from its Source")
		}
		if hash == "" {
			hash = linkHash(link)
		}
	}
	if file != nil && d.Protocol == "torrent" && packedOnly(torrentFileNames(file)) && m.neverPacked(ctx, []int64{slotID}) {
		// Known from the .torrent before anything downloads.
		return "", false, releaseRefused{PackedReason}
	}
	if (d.Adapter == "qbittorrent" || d.Adapter == "builtin") && file != nil {
		// Some trackers print a newline after the file; qBittorrent reads past it.
		file = bytes.TrimRight(file, " \t\r\n")
		// Trackers, web seeds and DHT nodes in the file that point at home are left
		// out, and the info hash stays the same. A Source allowed on the local network
		// keeps them: its file is fetched only to learn the hash, and a tracker at home
		// is then the user's own.
		if !allowLocal {
			if file, err = safeTorrent(file); err != nil {
				return "", false, errors.New("the Release file is not a torrent")
			}
		}
		h, err := torrentFileHash(file)
		if err != nil {
			// Often a one-off page (a limit or a check) instead of the file, so try again
			// and do not turn the Release down.
			return "", false, errors.New("the Release file is not a torrent")
		}
		if hash != "" && !strings.EqualFold(hash, h) {
			return "", false, releaseRefused{"the torrent file does not match its info hash"}
		}
		if hash == "" {
			// The hash came from the file, so the earlier look for it did not run,
			// and adding a torrent the engine already has would fail.
			if j, err := e.Get(ctx, h); err == nil {
				if skip[j.ID] {
					return "", false, errors.New("the torrent belongs to another download or category")
				}
				if hiddenItem(d, j) {
					return "", false, ErrOutsideTorrent
				}
				if j.ID != "" {
					h = j.ID
				}
				return h, d.Category != "" && j.Category == d.Category, nil
			}
		}
		hash = h
	}
	// qBittorrent answers an add without an id, so HolyArrs follows the torrent by
	// its info hash, from the Release or its magnet link. Without one the torrent
	// would download unseen, so it is not sent.
	if (d.Adapter == "qbittorrent" || d.Adapter == "builtin") && hash == "" {
		if hash = linkHash(link); hash == "" {
			return "", false, releaseRefused{"the Release has no info hash, so " + d.Name + "'s download of it could not be followed"}
		}
	}
	done, err := m.space(ctx, d.URL)
	if err != nil {
		return "", false, err
	}
	req := AddRequest{URL: link, File: file, Name: rel.Name, Category: d.Category, SavePath: m.SavePath, InfoHash: hash, Skip: skip,
		AllowLocal: allowLocal, SourceURL: src.URL, OperationKey: fmt.Sprintf("%d:%d:%d", d.ID, rel.ID, slotID), Stopped: stopped}
	if a != nil {
		req.AttemptMarker, req.ReconcileOnly = a.marker, !a.created
	}
	ext, err = e.Add(ctx, req)
	done()
	if err != nil {
		log.Printf("downloads: warning: sending %q to %s did not go through: %s", rel.Name, d.Name, sendReply(err))
		// Only a Downloader that did not answer, or turned down the sign-in, rests. One
		// that answered and refused this Release (a bad link, no category) stays ready
		// for the next one.
		if unreachable(err) {
			m.downloaderFailed(ctx, d, err)
		}
		return "", false, fmt.Errorf("sending to %s: %w", d.Name, err)
	}
	if ext == "" {
		if a != nil {
			return "", false, ErrUncertain
		}
		return "", false, fmt.Errorf("%s gave no id for the Release (no info hash)", d.Name)
	}
	m.downloaderOK(ctx, d)
	return ext, true, nil
}

func jsonIDs(ids []int64) string {
	b, _ := json.Marshal(ids)
	return string(b)
}

// grabLinkAllowed applies the Source's network rule to a feed link before a
// Downloader gets it. Magnets are rebuilt by safeMagnet, and an address that
// qBittorrent or SABnzbd would fetch itself may not name a literal local,
// link-local or metadata host unless the Source may reach the local network.
func grabLinkAllowed(adapter, link string, allowLocal bool) (string, error) {
	if len(link) >= 7 && strings.EqualFold(link[:7], "magnet:") {
		clean, _, err := safeMagnet(link, allowLocal)
		return clean, err
	}
	if strings.HasPrefix(link, "plugin://") {
		return link, nil // fetched only through that plugin (grab_fetch)
	}
	if (adapter == "qbittorrent" || adapter == "sabnzbd" || adapter == "builtin" || PluginAdapter(adapter)) && !trackerAllowed(link, allowLocal) {
		return "", errors.New("the Release link points at a local or blocked address")
	}
	return link, nil
}

// notArrivedGrace is how long a send with an unknown outcome may stay missing
// from a Downloader that answers before HolyArrs takes it as never arrived. A
// Downloader still reading a large file shows the job well within it.
const notArrivedGrace = 10 * time.Minute

func (m *Manager) attemptOld(a *sendAttempt) bool {
	at, err := time.Parse(time.RFC3339Nano, a.CreatedAt)
	return err == nil && m.now().Sub(at) >= notArrivedGrace
}

// sendReply is the Downloader's answer for the log, on one line, with the
// unknown-outcome note last when there is one.
func sendReply(err error) string {
	s := err.Error()
	if errors.Is(err, ErrUncertain) {
		s = strings.Trim(strings.ReplaceAll(s, ErrUncertain.Error(), ""), "\n")
		if s == "" {
			s = "no reply"
		}
		s += " (outcome unknown; HolyArrs checks the Downloader's queue and history again)"
	}
	return strings.ReplaceAll(s, "\n", "; ")
}
