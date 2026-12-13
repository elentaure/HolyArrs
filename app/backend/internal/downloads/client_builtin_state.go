package downloads

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	dht "github.com/anacrolix/dht/v2"
	"github.com/anacrolix/dht/v2/krpc"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"github.com/anacrolix/torrent/types"
	"golang.org/x/time/rate"
)

// ErrBuiltinDir means the built-in torrent engine's save folder is missing,
// not writable, a root folder, or inside or holding HolyArrs's config folder.
var ErrBuiltinDir = errors.New("give the built-in torrent engine a writable full folder path outside HolyArrs's config folder")

const (
	builtinStateFile      = "state.json"
	builtinDHTNodesFile   = "dht_nodes.json"
	builtinMetainfoFolder = "metainfo"
	builtinFlushEvery     = 30 * time.Second
	builtinDefaultConns   = 55
	builtinMinBurst       = 64 << 10
	builtinDefaultBurst   = 1 << 20
)

type builtinState struct {
	Version     int                      `json:"version"`
	LimitDown   int64                    `json:"limit_down"`
	LimitUp     int64                    `json:"limit_up"`
	AllTimeDown int64                    `json:"all_time_down"`
	AllTimeUp   int64                    `json:"all_time_up"`
	Torrents    map[string]*builtinEntry `json:"torrents"`
}

type builtinEntry struct {
	Hash           string         `json:"hash"`
	Name           string         `json:"name"`
	Category       string         `json:"category"`
	SaveDir        string         `json:"save_dir"`
	Magnet         string         `json:"magnet,omitempty"`
	Paused         bool           `json:"paused"`
	AddedAt        int64          `json:"added_at"`
	DoneAt         int64          `json:"done_at,omitempty"`
	BaseDownloaded int64          `json:"base_downloaded,omitempty"`
	BaseUploaded   int64          `json:"base_uploaded,omitempty"`
	SeedingTime    int64          `json:"seeding_time,omitempty"`
	TimeActive     int64          `json:"time_active,omitempty"`
	LastActivity   int64          `json:"last_activity,omitempty"`
	SeenComplete   int64          `json:"seen_complete,omitempty"`
	FilePriorities map[int]int    `json:"file_priorities,omitempty"`
	LimitDown      int64          `json:"limit_down,omitempty"`
	LimitUp        int64          `json:"limit_up,omitempty"`
	ShareLimits    *ShareLimits   `json:"share_limits,omitempty"`
	Trackers       [][]string     `json:"trackers,omitempty"`
	Private        bool           `json:"private,omitempty"`

	// Runtime fields not written to disk.
	t           *torrent.Torrent         `json:"-"`
	store       storage.ClientImplCloser `json:"-"`
	prevDown    int64                    `json:"-"`
	prevUp      int64                    `json:"-"`
	speedDown   int64                    `json:"-"`
	speedUp     int64                    `json:"-"`
	metaSaved   bool                     `json:"-"`
	started     bool                     `json:"-"`
	lastErr     string                   `json:"-"`
	downLimiter *rate.Limiter            `json:"-"`
	upLimiter   *rate.Limiter            `json:"-"`
}

// sharedCompletion wraps one PieceCompletion so per-torrent storage Close calls
// do not close the bolt database shared across all torrents in this engine.
type sharedCompletion struct {
	storage.PieceCompletion
}

func (sharedCompletion) Close() error { return nil }

// checkBuiltinSaveDir checks that dir is a clean absolute path, not a root
// folder, and neither inside nor holding configDir.
func checkBuiltinSaveDir(dir, configDir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if !absPath(dir) {
		return "", ErrBuiltinDir
	}
	clean := filepath.Clean(dir)
	if filepath.Dir(clean) == clean {
		return "", ErrBuiltinDir
	}
	if cfg := strings.TrimSpace(configDir); cfg != "" {
		if abs, err := filepath.Abs(cfg); err == nil {
			cfg = abs
		}
		absDir := clean
		if abs, err := filepath.Abs(clean); err == nil {
			absDir = abs
		}
		if underAny(absDir, []string{cfg}) || underAny(cfg, []string{absDir}) {
			return "", ErrBuiltinDir
		}
	}
	return clean, nil
}

// checkBuiltinSaveDirWritable checks checkBuiltinSaveDir and verifies that the
// folder exists as a directory and is writable right now.
func checkBuiltinSaveDirWritable(dir, configDir string) (string, error) {
	clean, err := checkBuiltinSaveDir(dir, configDir)
	if err != nil {
		return "", err
	}
	fi, err := os.Stat(clean)
	if err != nil {
		return "", fmt.Errorf("%w: %s cannot be opened", ErrBuiltinDir, clean)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("%w: %s is not a folder", ErrBuiltinDir, clean)
	}
	probe, err := os.CreateTemp(clean, ".holyarrs-probe-*")
	if err != nil {
		return "", fmt.Errorf("%w: %s is not writable", ErrBuiltinDir, clean)
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return clean, nil
}

func (b *BuiltinTorrent) metainfoPath(hash string) string {
	return filepath.Join(b.stateDir, builtinMetainfoFolder, strings.ToLower(hash)+".torrent")
}

func (b *BuiltinTorrent) saveMetainfo(hash string, raw []byte) error {
	if len(raw) == 0 {
		return nil
	}
	dir := filepath.Join(b.stateDir, builtinMetainfoFolder)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	dst := b.metainfoPath(hash)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func (b *BuiltinTorrent) saveMetainfoFromTorrent(e *builtinEntry) {
	if e.t == nil || e.t.Info() == nil {
		return
	}
	mi := e.t.Metainfo()
	var buf bytes.Buffer
	if err := mi.Write(&buf); err != nil {
		return
	}
	if err := b.saveMetainfo(e.Hash, buf.Bytes()); err == nil {
		e.metaSaved = true
	}
}

func (b *BuiltinTorrent) loadState() (builtinState, error) {
	st := builtinState{Version: 1, Torrents: map[string]*builtinEntry{}}
	raw, err := os.ReadFile(filepath.Join(b.stateDir, builtinStateFile))
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return builtinState{Version: 1, Torrents: map[string]*builtinEntry{}}, err
	}
	if st.Torrents == nil {
		st.Torrents = map[string]*builtinEntry{}
	}
	return st, nil
}

// saveStateLocked persists engine state atomically. Caller must hold b.mu.
func (b *BuiltinTorrent) saveStateLocked() error {
	snap := builtinState{
		Version:     1,
		LimitDown:   b.limitDown,
		LimitUp:     b.limitUp,
		AllTimeDown: b.allTimeDown,
		AllTimeUp:   b.allTimeUp,
		Torrents:    make(map[string]*builtinEntry, len(b.entries)),
	}
	for h, e := range b.entries {
		cp := *e
		// Fold live session counters into the saved snapshot without mutating e's
		// baseline, so a crash or restart keeps cumulative ratio and byte totals.
		if e.t != nil {
			stats := e.t.Stats()
			cp.BaseDownloaded = e.BaseDownloaded + max(0, stats.BytesReadData.Int64())
			cp.BaseUploaded = e.BaseUploaded + max(0, stats.BytesWrittenData.Int64())
		}
		if e.FilePriorities != nil {
			cp.FilePriorities = make(map[int]int, len(e.FilePriorities))
			for k, v := range e.FilePriorities {
				cp.FilePriorities[k] = v
			}
		}
		if e.ShareLimits != nil {
			sl := *e.ShareLimits
			cp.ShareLimits = &sl
		}
		snap.Torrents[h] = &cp
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	dst := filepath.Join(b.stateDir, builtinStateFile)
	tmp := dst + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	b.dirty = false
	b.lastFlush = time.Now()
	return os.Rename(tmp, dst)
}

func (b *BuiltinTorrent) tickLoop() {
	defer b.wg.Done()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-b.stopCh:
			return
		case now := <-t.C:
			b.tick(now)
		}
	}
}

func (b *BuiltinTorrent) tick(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	unixNow := now.Unix()
	for _, e := range b.entries {
		if e.t == nil {
			continue
		}
		stats := e.t.Stats()
		curDown := max(0, stats.BytesReadData.Int64())
		curUp := max(0, stats.BytesWrittenData.Int64())
		dDown := max(0, curDown-e.prevDown)
		dUp := max(0, curUp-e.prevUp)
		e.prevDown, e.prevUp = curDown, curUp
		e.speedDown, e.speedUp = dDown, dUp
		if dDown > 0 || dUp > 0 {
			e.LastActivity = unixNow
			b.sessionDown += dDown
			b.sessionUp += dUp
			b.allTimeDown += dDown
			b.allTimeUp += dUp
			b.dirty = true
		}
		complete := e.t.Info() != nil && e.t.Length() > 0 && e.t.BytesMissing() == 0
		if complete {
			if e.DoneAt == 0 {
				e.DoneAt = unixNow
				b.dirty = true
			}
			e.SeenComplete = unixNow
		} else if stats.ConnectedSeeders > 0 {
			e.SeenComplete = unixNow
		}
		if e.t.Info() != nil && !e.metaSaved {
			if name := e.t.Name(); name != "" {
				e.Name = name
			}
			if info := e.t.Info(); info != nil && info.Private != nil && *info.Private {
				e.Private = true
			}
			b.saveMetainfoFromTorrent(e)
			b.dirty = true
		}
		if !e.Paused {
			e.TimeActive++
			if complete {
				e.SeedingTime++
			}
			b.dirty = true
			if complete && e.ShareLimits != nil && b.shareLimitHit(e, curDown, curUp, unixNow) {
				b.pauseEntryLocked(e)
				b.dirty = true
			}
		}
	}
	if b.dirty && now.Sub(b.lastFlush) >= builtinFlushEvery {
		_ = b.saveStateLocked()
		if !b.dhtOff {
			b.saveDHTNodes()
		}
	}
}

func (b *BuiltinTorrent) shareLimitHit(e *builtinEntry, curDown, curUp, unixNow int64) bool {
	sl := e.ShareLimits
	if sl == nil {
		return false
	}
	if sl.Ratio > 0 {
		ratio := entryRatio(e, curDown, curUp)
		if ratio >= sl.Ratio {
			return true
		}
	}
	if sl.SeedingMinutes > 0 && e.SeedingTime >= sl.SeedingMinutes*60 {
		return true
	}
	if sl.InactiveMinutes > 0 && e.LastActivity > 0 && unixNow-e.LastActivity >= sl.InactiveMinutes*60 {
		return true
	}
	return false
}

func entryRatio(e *builtinEntry, curDown, curUp int64) float64 {
	up := e.BaseUploaded + max(0, curUp)
	down := e.BaseDownloaded + max(0, curDown)
	if down == 0 && e.t != nil && e.t.Info() != nil {
		down = e.t.Length()
	}
	if down <= 0 || up <= 0 {
		return 0
	}
	return float64(up) / float64(down)
}

func toPiecePriority(p int) types.PiecePriority {
	switch p {
	case 0:
		return types.PiecePriorityNone
	case 6:
		return types.PiecePriorityHigh
	case 7:
		return types.PiecePriorityNow
	default:
		return types.PiecePriorityNormal
	}
}

func fromPiecePriority(p types.PiecePriority) int {
	switch p {
	case types.PiecePriorityNone:
		return 0
	case types.PiecePriorityHigh, types.PiecePriorityReadahead, types.PiecePriorityNext:
		return 6
	case types.PiecePriorityNow:
		return 7
	default:
		return 1
	}
}

func applyRateLimit(lim *rate.Limiter, bytesPerSec int64) {
	if lim == nil {
		return
	}
	if bytesPerSec <= 0 {
		lim.SetLimit(rate.Inf)
		lim.SetBurst(builtinDefaultBurst)
		return
	}
	burst := max(int(bytesPerSec), builtinMinBurst)
	lim.SetLimit(rate.Limit(bytesPerSec))
	lim.SetBurst(burst)
}

func newLimiter(bytesPerSec int64) *rate.Limiter {
	lim := rate.NewLimiter(rate.Inf, builtinDefaultBurst)
	applyRateLimit(lim, bytesPerSec)
	return lim
}

// filterDHTAddrsByNetwork keeps only bootstrap addresses matching the UDP socket family.
func filterDHTAddrsByNetwork(network string, addrs []dht.Addr) []dht.Addr {
	wantV4 := strings.HasSuffix(network, "4")
	wantV6 := strings.HasSuffix(network, "6")
	if !wantV4 && !wantV6 {
		return addrs
	}
	out := make([]dht.Addr, 0, len(addrs))
	for _, a := range addrs {
		ip := a.IP()
		if ip == nil {
			continue
		}
		isV4 := ip.To4() != nil
		if (wantV4 && isV4) || (wantV6 && !isV4) {
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		return addrs
	}
	return out
}

// saveDHTNodes writes current DHT routing table nodes so restarts bootstrap warm.
func (b *BuiltinTorrent) saveDHTNodes() {
	if b.cl == nil {
		return
	}
	seen := map[string]bool{}
	var encoded []string
	for _, ds := range b.cl.DhtServers() {
		w, ok := ds.(torrent.AnacrolixDhtServerWrapper)
		if !ok || w.Server == nil {
			continue
		}
		for _, ni := range w.Server.Nodes() {
			if ni.Addr.IP == nil || ni.Addr.Port <= 0 {
				continue
			}
			line := hex.EncodeToString(ni.ID[:]) + "@" + net.JoinHostPort(ni.Addr.IP.String(), strconv.Itoa(ni.Addr.Port))
			if seen[line] {
				continue
			}
			seen[line] = true
			encoded = append(encoded, line)
			if len(encoded) >= 256 {
				break
			}
		}
	}
	if len(encoded) == 0 {
		return
	}
	raw, err := json.Marshal(encoded)
	if err != nil {
		return
	}
	dst := filepath.Join(b.stateDir, builtinDHTNodesFile)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o640); err == nil {
		_ = os.Rename(tmp, dst)
	}
}

// loadDHTNodes seeds each DHT server with nodes saved from previous runs.
func (b *BuiltinTorrent) loadDHTNodes() {
	if b.cl == nil {
		return
	}
	raw, err := os.ReadFile(filepath.Join(b.stateDir, builtinDHTNodesFile))
	if err != nil {
		return
	}
	var encoded []string
	if json.Unmarshal(raw, &encoded) != nil {
		return
	}
	for _, line := range encoded {
		idHex, hostPort, ok := strings.Cut(line, "@")
		if !ok {
			continue
		}
		idBytes, err := hex.DecodeString(idHex)
		if err != nil || len(idBytes) != 20 {
			continue
		}
		host, portStr, err := net.SplitHostPort(hostPort)
		if err != nil {
			continue
		}
		ip := net.ParseIP(host)
		port, err := strconv.Atoi(portStr)
		if ip == nil || err != nil || port <= 0 || port > 65535 {
			continue
		}
		var ni krpc.NodeInfo
		copy(ni.ID[:], idBytes)
		ni.Addr = krpc.NodeAddr{IP: ip, Port: port}
		isV4 := ip.To4() != nil
		for _, ds := range b.cl.DhtServers() {
			addr := ds.Addr()
			if addr == nil {
				continue
			}
			ua, ok := addr.(*net.UDPAddr)
			if ok && (ua.IP.To4() != nil) != isV4 {
				continue
			}
			_ = ds.AddNode(ni)
		}
	}
}

func loadMetainfoBytes(raw []byte) (*metainfo.MetaInfo, error) {
	mi, err := metainfo.Load(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid torrent file: %w", err)
	}
	return mi, nil
}
