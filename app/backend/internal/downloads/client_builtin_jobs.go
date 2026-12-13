package downloads

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/anacrolix/torrent"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

func (b *BuiltinTorrent) restoreEntry(saved *builtinEntry) error {
	hash := strings.ToLower(saved.Hash)
	var (
		spec      *torrent.TorrentSpec
		metaSaved bool
	)
	if raw, err := os.ReadFile(b.metainfoPath(hash)); err == nil && len(raw) > 0 {
		mi, err := loadMetainfoBytes(raw)
		if err != nil {
			return err
		}
		spec, err = torrent.TorrentSpecFromMetaInfoErr(mi)
		if err != nil {
			return err
		}
		metaSaved = true
	} else if saved.Magnet != "" {
		m := saved.Magnet
		if norm, _, ok := normalizeMagnetURI(m); ok {
			m = norm
		}
		var err error
		spec, err = torrent.TorrentSpecFromMagnetUri(m)
		if err != nil {
			return err
		}
	} else {
		return errors.New("no saved metainfo or magnet")
	}

	dir := saved.SaveDir
	if dir == "" {
		dir = filepath.Join(b.saveDir, saved.Category)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	store := b.newStorage(dir)
	spec.Storage = store
	if saved.Paused {
		spec.DisallowDataDownload = true
		spec.DisallowDataUpload = true
	}
	if len(saved.Trackers) > 0 {
		spec.Trackers = cloneTrackers(saved.Trackers)
	}
	t, _, err := b.cl.AddTorrentSpec(spec)
	if err != nil {
		_ = store.Close()
		return err
	}
	e := *saved
	e.Hash = hash
	e.SaveDir = dir
	e.t = t
	e.store = store
	e.metaSaved = metaSaved
	if e.LimitDown > 0 || e.LimitUp > 0 {
		e.downLimiter = newLimiter(e.LimitDown)
		e.upLimiter = newLimiter(e.LimitUp)
		t.SetRateLimiters(e.downLimiter, e.upLimiter)
	}
	b.mu.Lock()
	b.entries[hash] = &e
	if e.Paused {
		b.pauseEntryLocked(&e)
	} else {
		b.startEntryLocked(&e)
	}
	needsWatch := !e.started || !e.metaSaved
	b.mu.Unlock()
	if needsWatch {
		b.watchInfo(&e)
	}
	return nil
}

func (b *BuiltinTorrent) watchInfo(e *builtinEntry) {
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		// Re-announce to trackers and DHT while waiting for magnet metadata:
		// anacrolix/torrent's internal dhtAnnouncer sleeps 15 minutes after a
		// cold-table announce even once the DHT table populates seconds later.
		delays := []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second}
		step := 0
		nextDelay := func() time.Duration {
			if step < len(delays) {
				d := delays[step]
				step++
				return d
			}
			return 30 * time.Second
		}
		timer := time.NewTimer(nextDelay())
		defer timer.Stop()
	waitLoop:
		for {
			select {
			case <-b.stopCh:
				return
			case <-e.t.Closed():
				return
			case <-e.t.GotInfo():
				break waitLoop
			case <-timer.C:
				e.t.Reannounce()
				if !e.Private && !b.dhtOff {
					b.announceDHT(e.t, 20*time.Second)
				}
				timer.Reset(nextDelay())
			}
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.closed || b.entries[e.Hash] != e {
			return
		}
		if name := e.t.Name(); name != "" {
			e.Name = name
		}
		if info := e.t.Info(); info != nil && info.Private != nil && *info.Private {
			e.Private = true
		}
		b.saveMetainfoFromTorrent(e)
		if e.Paused {
			// Metadata arrived for a torrent added stopped; now drop peer slots.
			e.t.DisallowDataDownload()
			e.t.DisallowDataUpload()
			e.t.SetMaxEstablishedConns(0)
		} else {
			b.applyPrioritiesLocked(e)
		}
		_ = b.saveStateLocked()
	}()
}

// announceDHT runs a bounded DHT announce on each active DHT server for t.
func (b *BuiltinTorrent) announceDHT(t *torrent.Torrent, maxWait time.Duration) {
	if b.cl == nil || t == nil || b.dhtOff {
		return
	}
	for _, ds := range b.cl.DhtServers() {
		done, stop, err := t.AnnounceToDht(ds)
		if err != nil {
			continue
		}
		b.wg.Add(1)
		go func() {
			defer b.wg.Done()
			defer stop()
			tm := time.NewTimer(maxWait)
			defer tm.Stop()
			select {
			case <-done:
			case <-t.GotInfo():
			case <-t.Closed():
			case <-b.stopCh:
			case <-tm.C:
			}
		}()
	}
}

func (b *BuiltinTorrent) pauseEntryLocked(e *builtinEntry) {
	e.Paused = true
	e.speedDown, e.speedUp = 0, 0
	if e.t != nil {
		e.t.DisallowDataDownload()
		e.t.DisallowDataUpload()
		if e.t.Info() != nil {
			e.t.SetMaxEstablishedConns(0)
		} else {
			// Keep peer slots open until metadata arrives so stopped magnets
			// (such as season packs choosing files) can resolve their file list.
			e.t.SetMaxEstablishedConns(builtinDefaultConns)
		}
	}
}

func (b *BuiltinTorrent) startEntryLocked(e *builtinEntry) {
	e.Paused = false
	if e.t != nil {
		e.t.SetMaxEstablishedConns(builtinDefaultConns)
		e.t.AllowDataDownload()
		e.t.AllowDataUpload()
		if e.t.Info() != nil {
			b.applyPrioritiesLocked(e)
		}
	}
}

func (b *BuiltinTorrent) applyPrioritiesLocked(e *builtinEntry) {
	if e.t == nil || e.t.Info() == nil {
		return
	}
	e.started = true
	if len(e.FilePriorities) == 0 {
		e.t.DownloadAll()
		return
	}
	for i, f := range e.t.Files() {
		prio, ok := e.FilePriorities[i]
		if !ok {
			prio = 1
		}
		f.SetPriority(toPiecePriority(prio))
	}
}

func (b *BuiltinTorrent) jobLocked(e *builtinEntry, withFiles bool) Job {
	j := Job{
		ID:           e.Hash,
		Name:         e.Name,
		Category:     e.Category,
		SavePath:     e.SaveDir,
		AddedAt:      e.AddedAt,
		DoneAt:       e.DoneAt,
		LimitDown:    e.LimitDown,
		LimitUp:      e.LimitUp,
		LastActivity: e.LastActivity,
		SeenComplete: e.SeenComplete,
		SeedingTime:  e.SeedingTime,
		TimeActive:   e.TimeActive,
		Speed:        e.speedDown,
		UpSpeed:      e.speedUp,
	}
	if e.ShareLimits != nil {
		sl := *e.ShareLimits
		j.Limits = &sl
	}
	if len(e.Trackers) > 0 && len(e.Trackers[0]) > 0 {
		j.Tracker = trackerHost(e.Trackers[0][0])
	}
	if e.t == nil {
		j.State, j.Detail = StatePaused, "pausedDL"
		return j
	}
	stats := e.t.Stats()
	curDown := max(0, stats.BytesReadData.Int64())
	curUp := max(0, stats.BytesWrittenData.Int64())
	j.Uploaded = e.BaseUploaded + curUp
	j.Ratio = entryRatio(e, curDown, curUp)
	j.Seeds = max(0, stats.ConnectedSeeders)
	j.Peers = max(0, stats.ActivePeers-stats.ConnectedSeeders)
	j.PeersTotal = max(0, stats.TotalPeers)

	info := e.t.Info()
	if info == nil {
		if e.Paused {
			j.State, j.Detail = StatePaused, "pausedDL"
		} else {
			j.State, j.Detail = StateDownloading, "metaDL"
		}
		return j
	}
	if name := e.t.Name(); name != "" {
		j.Name = name
	}
	j.Size = max(0, e.t.Length())
	j.ContentPath = filepath.Join(e.SaveDir, info.BestName())

	wantedTotal, wantedDone := int64(0), int64(0)
	files := e.t.Files()
	if withFiles {
		j.Files = make([]File, 0, len(files))
	}
	for i, f := range files {
		fl := max(0, f.Length())
		fc := clampInt64(f.BytesCompleted(), 0, fl)
		prio := fromPiecePriority(f.Priority())
		if p, ok := e.FilePriorities[i]; ok {
			prio = p
		}
		if prio > 0 {
			wantedTotal += fl
			wantedDone += fc
		}
		if withFiles {
			fp := float64(0)
			if fl > 0 {
				fp = float64(fc) / float64(fl)
			}
			j.Files = append(j.Files, File{
				Name:     filepath.ToSlash(f.Path()),
				Size:     fl,
				Progress: fp,
				Priority: prio,
			})
		}
	}

	if wantedTotal == 0 {
		wantedTotal = j.Size
		wantedDone = clampInt64(e.t.BytesCompleted(), 0, j.Size)
	}
	if wantedTotal > 0 {
		j.Progress = float64(wantedDone) / float64(wantedTotal)
	}
	missing := max(0, wantedTotal-wantedDone)
	complete := wantedTotal > 0 && missing == 0
	checking := stats.PiecesHashing > 0 || stats.PiecesQueuedForHash > 0

	switch {
	case e.lastErr != "":
		j.State, j.Detail = StateFailed, "error"
	case complete && e.Paused:
		j.State, j.Detail = StateFinished, "pausedUP"
		j.Progress = 1
	case complete && checking:
		j.State, j.Detail = StateFinished, "checkingUP"
		j.Progress = 1
	case complete:
		j.State = StateFinished
		j.Progress = 1
		if j.UpSpeed > 0 {
			j.Detail = "uploading"
		} else {
			j.Detail = "stalledUP"
		}
	case e.Paused:
		j.State, j.Detail = StatePaused, "pausedDL"
	case checking:
		j.State, j.Detail = StateDownloading, "checkingDL"
	case j.Speed > 0:
		j.State, j.Detail = StateDownloading, "downloading"
		j.ETA = missing / j.Speed
	default:
		j.State, j.Detail = StateDownloading, "stalledDL"
	}
	return j
}

func (b *BuiltinTorrent) deleteTargetLocked(ctx context.Context, e *builtinEntry) (filesTarget, string) {
	if b.keep == nil {
		return filesTarget{}, "HolyArrs does not know its Library folders here"
	}
	keep, err := b.keep(ctx)
	if err != nil {
		return filesTarget{}, "HolyArrs could not read its Library folders"
	}
	if e.t == nil || e.t.Info() == nil {
		return filesTarget{}, "the torrent has no files on disk yet"
	}
	name := e.t.Info().BestName()
	content := filepath.Join(e.SaveDir, name)
	others := make([]string, 0, len(b.entries))
	for h, o := range b.entries {
		if h == e.Hash || o.t == nil || o.t.Info() == nil {
			continue
		}
		others = append(others, filepath.Join(o.SaveDir, o.t.Info().BestName()))
	}
	cats := append([]string{b.category, e.Category}, b.others...)
	return safeDeleteTarget(deleteAsk{
		client:   "Built-in",
		content:  content,
		name:     name,
		others:   others,
		saveRoot: b.saveDir,
		cats:     cats,
	}, keep)
}

func clampInt64(v, lo, hi int64) int64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func cloneTrackers(in [][]string) [][]string {
	if len(in) == 0 {
		return nil
	}
	out := make([][]string, len(in))
	for i, tier := range in {
		out[i] = slices.Clone(tier)
	}
	return out
}

func randomSessionID() string {
	var buf [16]byte
	_, _ = rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}

// AddPeerAddr injects a peer address directly into a torrent (useful in loopback tests).
func (b *BuiltinTorrent) AddPeerAddr(hash, addr string) error {
	h, err := qbitHash(hash)
	if err != nil {
		return err
	}
	b.mu.Lock()
	e, ok := b.entries[h]
	b.mu.Unlock()
	if !ok || e.t == nil {
		return ErrNotFound
	}
	e.t.AddPeers([]torrent.PeerInfo{{Addr: stringPeerAddr(addr)}})
	return nil
}

type stringPeerAddr string

func (a stringPeerAddr) String() string { return string(a) }

// normalizeMagnetURI parses a magnet URI, extracts its canonical lowercase hex
// info hash, and rewrites any 32-character base32 urn:btih hash to 40-character
// hex so anacrolix/torrent's strict uppercase base32 decoder never rejects it
// after safeMagnet lowercases xt values.
func normalizeMagnetURI(raw string) (normalized, hash string, ok bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) < 8 || !strings.EqualFold(raw[:8], "magnet:?") {
		return "", "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", false
	}
	q := u.Query()
	xts := q["xt"]
	if len(xts) == 0 {
		return "", "", false
	}
	var v1Hash, v2Hash string
	rewrote := false
	newXTs := make([]string, 0, len(xts))
	for _, xt := range xts {
		low := strings.ToLower(xt)
		if rest, found := strings.CutPrefix(low, "urn:btih:"); found {
			switch len(rest) {
			case 40:
				if releasename.ValidInfoHash(rest) {
					v1Hash = rest
					newXTs = append(newXTs, "urn:btih:"+rest)
					continue
				}
			case 32:
				if b, err := base32.StdEncoding.DecodeString(strings.ToUpper(rest)); err == nil && len(b) == 20 {
					v1Hash = hex.EncodeToString(b)
					newXTs = append(newXTs, "urn:btih:"+v1Hash)
					rewrote = true
					continue
				}
			}
			return "", "", false
		}
		if rest, found := strings.CutPrefix(low, "urn:btmh:1220"); found && len(rest) == 64 && isHex(rest, 64) {
			v2Hash = rest
			newXTs = append(newXTs, "urn:btmh:1220"+rest)
			continue
		}
		newXTs = append(newXTs, xt)
	}
	hash = v1Hash
	if hash == "" {
		hash = v2Hash
	}
	if hash == "" {
		return "", "", false
	}
	if !rewrote {
		return raw, hash, true
	}
	q["xt"] = newXTs
	// Re-encode keeping xt= unescaped (colons intact) as standard magnet URIs do.
	var parts []string
	for _, xt := range q["xt"] {
		parts = append(parts, "xt="+xt)
	}
	q.Del("xt")
	if rest := q.Encode(); rest != "" {
		parts = append(parts, rest)
	}
	return "magnet:?" + strings.Join(parts, "&"), hash, true
}
