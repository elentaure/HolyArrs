package downloads

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/files"
)

// PauseItem pauses one torrent.
func (b *BuiltinTorrent) PauseItem(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return ErrNotFound
	}
	b.pauseEntryLocked(e)
	return b.saveStateLocked()
}

// ResumeItem resumes one paused torrent.
func (b *BuiltinTorrent) ResumeItem(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return ErrNotFound
	}
	b.startEntryLocked(e)
	if e.t != nil {
		e.t.Reannounce()
	}
	return b.saveStateLocked()
}

// PauseAll pauses every torrent in the built-in engine.
func (b *BuiltinTorrent) PauseAll(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, e := range b.entries {
		b.pauseEntryLocked(e)
	}
	return b.saveStateLocked()
}

// ResumeAll resumes every paused torrent in the built-in engine.
func (b *BuiltinTorrent) ResumeAll(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, e := range b.entries {
		b.startEntryLocked(e)
		if e.t != nil {
			e.t.Reannounce()
		}
	}
	return b.saveStateLocked()
}

// MoveTop is not supported because the built-in engine runs torrents without a fixed queue.
func (b *BuiltinTorrent) MoveTop(context.Context, string) error {
	return ErrQueueOff
}

// SetSpeedLimit sets global download and upload caps in bytes per second; 0 removes a cap.
func (b *BuiltinTorrent) SetSpeedLimit(ctx context.Context, down, up int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	down, up = max(0, down), max(0, up)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.limitDown, b.limitUp = down, up
	applyRateLimit(b.downLimiter, down)
	applyRateLimit(b.upLimiter, up)
	return b.saveStateLocked()
}

// Status reports the built-in engine's aggregate speeds, totals, caps and free disk space.
func (b *BuiltinTorrent) Status(ctx context.Context) (ClientStatus, error) {
	if err := ctx.Err(); err != nil {
		return ClientStatus{}, err
	}
	b.mu.Lock()
	st := ClientStatus{
		SpeedLimit:  b.limitDown,
		UpLimit:     b.limitUp,
		SessionDown: b.sessionDown,
		SessionUp:   b.sessionUp,
		AllTimeDown: b.allTimeDown,
		AllTimeUp:   b.allTimeUp,
		Connection:  "connected",
	}
	st.Paused = len(b.entries) > 0
	for _, e := range b.entries {
		st.Speed += e.speedDown
		st.UpSpeed += e.speedUp
		if !e.Paused {
			st.Paused = false
		}
	}
	saveDir := b.saveDir
	b.mu.Unlock()

	if free, err := files.DiskFree(saveDir); err == nil {
		st.FreeSpace = int64(free)
	}
	return st, nil
}

// Recheck verifies the torrent's pieces on disk.
func (b *BuiltinTorrent) Recheck(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}
	b.mu.Lock()
	e, ok := b.entries[h]
	b.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if e.t == nil || e.t.Info() == nil {
		return nil
	}
	return e.t.VerifyDataContext(ctx)
}

// Reannounce triggers an immediate tracker and DHT announce for the torrent.
func (b *BuiltinTorrent) Reannounce(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}
	b.mu.Lock()
	e, ok := b.entries[h]
	b.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if e.t != nil {
		e.t.Reannounce()
		if !e.Private && !b.dhtOff {
			b.announceDHT(e.t, 20*time.Second)
		}
	}
	return nil
}

// Trackers returns the torrent's tiered trackers (redacted) plus DHT, PeX and LSD rows.
func (b *BuiltinTorrent) Trackers(ctx context.Context, id string) ([]Tracker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	h, err := qbitHash(id)
	if err != nil {
		return nil, ErrNotFound
	}
	b.mu.Lock()
	e, ok := b.entries[h]
	if !ok {
		b.mu.Unlock()
		return nil, ErrNotFound
	}
	tiers := cloneTrackers(e.Trackers)
	if len(tiers) == 0 && e.t != nil {
		mi := e.t.Metainfo()
		tiers = mi.UpvertedAnnounceList()
	}
	private := e.Private
	if !private && e.t != nil && e.t.Info() != nil && e.t.Info().Private != nil {
		private = *e.t.Info().Private
	}
	paused := e.Paused
	var seeds, peers int
	if e.t != nil {
		stats := e.t.Stats()
		seeds = max(0, stats.ConnectedSeeders)
		peers = max(0, stats.ActivePeers-stats.ConnectedSeeders)
	}
	dhtOff, pexOff, lsdOff := b.dhtOff, b.pexOff, b.lsdOff
	b.mu.Unlock()

	out := make([]Tracker, 0, len(tiers)+3)
	for tierIdx, tier := range tiers {
		for _, raw := range tier {
			st := "working"
			if paused {
				st = "not_contacted"
			}
			out = append(out, Tracker{
				URL:    trackerHost(raw),
				Tier:   tierIdx,
				Status: st,
				Seeds:  seeds,
				Peers:  peers,
				Ref:    trackerRef(raw),
			})
		}
	}

	fixedState := func(off bool) (string, string) {
		if private {
			return "disabled", "Private torrent"
		}
		if off {
			return "disabled", ""
		}
		return "working", ""
	}
	dhtSt, dhtMsg := fixedState(dhtOff)
	pexSt, pexMsg := fixedState(pexOff)
	lsdSt, lsdMsg := fixedState(lsdOff)
	out = append(out,
		Tracker{URL: "DHT", Tier: -1, Status: dhtSt, Message: dhtMsg, Fixed: true},
		Tracker{URL: "PeX", Tier: -1, Status: pexSt, Message: pexMsg, Fixed: true},
		Tracker{URL: "LSD", Tier: -1, Status: lsdSt, Message: lsdMsg, Fixed: true},
	)
	return out, nil
}

// Peers returns the torrent's currently connected peers sorted by address.
func (b *BuiltinTorrent) Peers(ctx context.Context, id string) ([]Peer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	h, err := qbitHash(id)
	if err != nil {
		return nil, ErrNotFound
	}
	b.mu.Lock()
	e, ok := b.entries[h]
	b.mu.Unlock()
	if !ok {
		return nil, ErrNotFound
	}
	if e.t == nil {
		return []Peer{}, nil
	}
	numPieces := 0
	if e.t.Info() != nil {
		numPieces = e.t.NumPieces()
	}
	conns := e.t.PeerConns()
	out := make([]Peer, 0, len(conns))
	for _, pc := range conns {
		ps := pc.Stats()
		prog := float64(0)
		if numPieces > 0 {
			prog = min(1.0, float64(ps.RemotePieceCount)/float64(numPieces))
		}
		client := ""
		if v, ok := pc.PeerClientName.Load().(string); ok {
			client = v
		}
		addr := ""
		if pc.RemoteAddr != nil {
			addr = pc.RemoteAddr.String()
		}
		out = append(out, Peer{
			Address:  addr,
			Client:   client,
			Progress: prog,
			Speed:    max(0, int64(ps.DownloadRate)),
			UpSpeed:  max(0, int64(ps.LastWriteUploadRate)),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out, nil
}

// Properties returns detailed counters and timestamps for one torrent.
func (b *BuiltinTorrent) Properties(ctx context.Context, id string) (TorrentDetail, error) {
	if err := ctx.Err(); err != nil {
		return TorrentDetail{}, err
	}
	h, err := qbitHash(id)
	if err != nil {
		return TorrentDetail{}, ErrNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return TorrentDetail{}, ErrNotFound
	}
	j := b.jobLocked(e, false)
	when := func(s int64) *time.Time {
		if s <= 0 {
			return nil
		}
		t := time.Unix(s, 0).UTC()
		return &t
	}
	priv := e.Private
	var down, up, wasted int64
	if e.t != nil {
		stats := e.t.Stats()
		down = e.BaseDownloaded + max(0, stats.BytesReadData.Int64())
		up = e.BaseUploaded + max(0, stats.BytesWrittenData.Int64())
		wasted = max(0, stats.ChunksReadWasted.Int64()) * 16384
		if info := e.t.Info(); info != nil && info.Private != nil {
			priv = *info.Private
		}
	}
	return TorrentDetail{
		Size:         j.Size,
		Downloaded:   down,
		Uploaded:     up,
		Wasted:       wasted,
		Speed:        j.Speed,
		UpSpeed:      j.UpSpeed,
		ETA:          j.ETA,
		Ratio:        j.Ratio,
		Seeds:        j.Seeds,
		SeedsTotal:   j.SeedsTotal,
		Peers:        j.Peers,
		PeersTotal:   j.PeersTotal,
		AddedAt:      when(e.AddedAt),
		DoneAt:       when(e.DoneAt),
		SavePath:     e.SaveDir,
		Private:      &priv,
		SeedingTime:  e.SeedingTime,
		TimeActive:   e.TimeActive,
		LastSeen:     when(e.SeenComplete),
		LastActivity: when(e.LastActivity),
	}, nil
}

// TorrentFiles lists a torrent's files and their current priority.
func (b *BuiltinTorrent) TorrentFiles(ctx context.Context, id string) ([]TorrentFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	h, err := qbitHash(id)
	if err != nil {
		return nil, ErrNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return nil, ErrNotFound
	}
	if e.t == nil || e.t.Info() == nil {
		return []TorrentFile{}, nil
	}
	fs := e.t.Files()
	out := make([]TorrentFile, 0, len(fs))
	for i, f := range fs {
		fl := max(0, f.Length())
		fc := clampInt64(f.BytesCompleted(), 0, fl)
		fp := float64(0)
		if fl > 0 {
			fp = float64(fc) / float64(fl)
		}
		prio := fromPiecePriority(f.Priority())
		if p, ok := e.FilePriorities[i]; ok {
			prio = p
		}
		out = append(out, TorrentFile{
			Index:    i,
			Name:     filepath.ToSlash(f.Path()),
			Size:     fl,
			Progress: fp,
			Priority: prio,
		})
	}
	return out, nil
}

// SetFilePriority sets the priority (0, 1, 6 or 7) of the given file indexes.
func (b *BuiltinTorrent) SetFilePriority(ctx context.Context, id string, indexes []int, priority int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}
	switch priority {
	case 0, 1, 6, 7:
	default:
		return ErrFilePriority
	}
	if len(indexes) == 0 {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return ErrNotFound
	}
	if e.t == nil || e.t.Info() == nil {
		return errors.New("torrent metadata has not arrived yet")
	}
	fs := e.t.Files()
	for _, idx := range indexes {
		if idx < 0 || idx >= len(fs) {
			return ErrNotFound
		}
	}
	if e.FilePriorities == nil {
		e.FilePriorities = map[int]int{}
	}
	pp := toPiecePriority(priority)
	for _, idx := range indexes {
		e.FilePriorities[idx] = priority
		fs[idx].SetPriority(pp)
	}
	return b.saveStateLocked()
}

// AddTorrents adds a manual batch of magnets, web .torrent links, info hashes
// and uploaded .torrent files.
func (b *BuiltinTorrent) AddTorrents(ctx context.Context, batch AddBatch) (AddOutcome, error) {
	var out AddOutcome
	cat := strings.TrimSpace(batch.Category)
	if cat == "" {
		cat = b.category
	}
	if cat == "" {
		cat = "holyarrs"
	}

	b.mu.Lock()
	have := make(map[string]bool, len(b.entries))
	for h := range b.entries {
		have[h] = true
	}
	b.mu.Unlock()

	seen := map[string]bool{}
	var reqs []AddRequest

	for _, raw := range batch.Links {
		l := strings.TrimSpace(raw)
		if l == "" {
			continue
		}
		low := strings.ToLower(l)
		switch {
		case strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://"):
			data, err := fetchTorrentLink(ctx, l, batch.AllowLocal && batch.LocalHosts[sourceLocalHost(l, true)])
			if err != nil {
				out.Bad = append(out.Bad, linkName(l))
				out.Failed++
				continue
			}
			batch.Files = append(batch.Files, TorrentUpload{Name: linkName(l), Data: data})
		case strings.HasPrefix(low, "magnet:"):
			clean, dropped, err := safeMagnet(l, batch.AllowLocal || b.allowLocal)
			if err != nil {
				out.Bad = append(out.Bad, "a magnet link")
				out.Failed++
				continue
			}
			out.Dropped += dropped
			norm, h, ok := normalizeMagnetURI(clean)
			if !ok {
				out.Bad = append(out.Bad, "a magnet link")
				out.Failed++
				continue
			}
			if have[h] || seen[h] {
				out.Duplicates++
				continue
			}
			seen[h] = true
			reqs = append(reqs, AddRequest{URL: norm, InfoHash: h, Category: cat, SavePath: batch.SavePath, Stopped: batch.Paused, AllowLocal: batch.AllowLocal})
		case isHex(low, 40):
			if have[low] || seen[low] {
				out.Duplicates++
				continue
			}
			seen[low] = true
			reqs = append(reqs, AddRequest{URL: "magnet:?xt=urn:btih:" + low, InfoHash: low, Category: cat, SavePath: batch.SavePath, Stopped: batch.Paused, AllowLocal: batch.AllowLocal})
		default:
			out.Bad = append(out.Bad, linkName(l))
			out.Failed++
		}
	}

	for _, f := range batch.Files {
		h, err := torrentFileHash(f.Data)
		if err != nil {
			out.Bad = append(out.Bad, f.Name)
			out.Failed++
			continue
		}
		if have[h] || seen[h] {
			out.Duplicates++
			continue
		}
		seen[h] = true
		reqs = append(reqs, AddRequest{File: f.Data, InfoHash: h, Name: f.Name, Category: cat, SavePath: batch.SavePath, Stopped: batch.Paused, AllowLocal: batch.AllowLocal})
	}

	if len(reqs) == 0 && out.Failed == 0 && out.Duplicates == 0 {
		return out, ErrNothingToAdd
	}
	for _, r := range reqs {
		if _, err := b.Add(ctx, r); err != nil {
			out.Failed++
			out.Bad = append(out.Bad, r.Name)
		} else {
			out.Added++
		}
	}
	return out, nil
}

// SaveBase returns the built-in engine's root folder and known category folders.
func (b *BuiltinTorrent) SaveBase(ctx context.Context) (SaveBase, error) {
	if err := ctx.Err(); err != nil {
		return SaveBase{}, err
	}
	cats := map[string]string{}
	for _, c := range append([]string{b.category}, b.others...) {
		if c != "" {
			cats[c] = filepath.Join(b.saveDir, c)
		}
	}
	b.mu.Lock()
	for _, e := range b.entries {
		if e.Category != "" {
			cats[e.Category] = e.SaveDir
		}
	}
	b.mu.Unlock()
	return SaveBase{Default: b.saveDir, Categories: cats}, nil
}

// Bulk applies one action across many torrents.
func (b *BuiltinTorrent) Bulk(ctx context.Context, action string, hashes []string) error {
	if len(hashes) == 0 {
		return nil
	}
	switch action {
	case BulkTop, BulkBottom, BulkUp, BulkDown:
		return ErrQueueOff
	case BulkStart, BulkForce:
		for _, h := range hashes {
			if err := b.ResumeItem(ctx, h); err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
		}
		return nil
	case BulkUnforce:
		return nil
	case BulkPause:
		for _, h := range hashes {
			if err := b.PauseItem(ctx, h); err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
		}
		return nil
	case BulkRecheck:
		for _, h := range hashes {
			if err := b.Recheck(ctx, h); err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
		}
		return nil
	case BulkReannounce:
		for _, h := range hashes {
			if err := b.Reannounce(ctx, h); err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
		}
		return nil
	default:
		return ErrBulkAction
	}
}

// RemoveMany removes multiple torrents from the engine.
func (b *BuiltinTorrent) RemoveMany(ctx context.Context, hashes []string, deleteFiles bool) error {
	for _, h := range hashes {
		if err := b.Remove(ctx, h, deleteFiles); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}

// SetShareLimits sets per-torrent seeding ratio/time limits.
func (b *BuiltinTorrent) SetShareLimits(ctx context.Context, hashes []string, l ShareLimits) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, raw := range hashes {
		h, err := qbitHash(raw)
		if err != nil {
			return err
		}
		e, ok := b.entries[h]
		if !ok {
			continue
		}
		cp := l
		e.ShareLimits = &cp
	}
	return b.saveStateLocked()
}

// SetLocation is not supported while a torrent is live.
func (b *BuiltinTorrent) SetLocation(context.Context, []string, string) error {
	return ErrNotSupported
}

// SetTorrentLimits caps per-torrent download and upload speeds in bytes per second.
func (b *BuiltinTorrent) SetTorrentLimits(ctx context.Context, hashes []string, down, up int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	down, up = max(0, down), max(0, up)
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, raw := range hashes {
		h, err := qbitHash(raw)
		if err != nil {
			return err
		}
		e, ok := b.entries[h]
		if !ok {
			continue
		}
		e.LimitDown, e.LimitUp = down, up
		if e.t != nil {
			if down == 0 && up == 0 {
				e.downLimiter, e.upLimiter = nil, nil
				e.t.SetRateLimiters(nil, nil)
			} else {
				e.downLimiter = newLimiter(down)
				e.upLimiter = newLimiter(up)
				e.t.SetRateLimiters(e.downLimiter, e.upLimiter)
			}
		}
	}
	return b.saveStateLocked()
}

// SetCategory changes a torrent's category label while keeping its files in place.
func (b *BuiltinTorrent) SetCategory(ctx context.Context, id, category string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}
	c, err := checkCategory(category, "builtin")
	if err != nil {
		return err
	}
	if c == "" {
		return ErrCategory
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return ErrNotFound
	}
	e.Category = c
	return b.saveStateLocked()
}
