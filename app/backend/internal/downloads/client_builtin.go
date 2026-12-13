package downloads

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/storage"
	"golang.org/x/time/rate"

	dht "github.com/anacrolix/dht/v2"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/releasename"
)

const builtinVersion = "1.0.0"

// BuiltinOptions configures the embedded BitTorrent engine.
type BuiltinOptions struct {
	// SaveDir is the root folder where downloaded files are saved, split into
	// one subfolder per category. It must not be inside or hold ConfigDir.
	SaveDir string
	// StateDir is where the engine keeps state.json, metainfo snapshots and
	// piece completion data (inside HolyArrs's config folder).
	StateDir string
	// ConfigDir is HolyArrs's config folder, used to reject SaveDir overlap.
	ConfigDir string
	Category  string
	Others    []string
	// Keep lists Library folders that safe file deletion must never touch.
	Keep func(ctx context.Context) ([]string, error)
	// LimitDown and LimitUp cap global speed in bytes per second, 0 for none.
	LimitDown, LimitUp int64
	// AllowLocal allows tracker/peer addresses on the local network (loopback
	// tests or home-network trackers). Cloud metadata endpoints remain blocked.
	AllowLocal bool
	// ListenPort is the BitTorrent TCP/uTP listen port (0 chooses an open port).
	ListenPort int
	// ListenHost optionally pins the listen address (e.g. "127.0.0.1" in tests).
	ListenHost string
	// Network switches, mainly for deterministic loopback tests.
	DisableDHT              bool
	DisablePEX              bool
	DisableLSD              bool
	DisableUTP              bool
	DisableIPv6             bool
	NoDefaultPortForwarding bool
}

// BuiltinTorrent is HolyArrs's embedded pure-Go BitTorrent download engine.
type BuiltinTorrent struct {
	saveDir    string
	stateDir   string
	configDir  string
	category   string
	others     []string
	keep       func(ctx context.Context) ([]string, error)
	allowLocal bool
	dhtOff     bool
	pexOff     bool
	lsdOff     bool
	sessionID  string

	cl             *torrent.Client
	defaultStorage storage.ClientImplCloser
	completion     storage.PieceCompletion
	downLimiter    *rate.Limiter
	upLimiter      *rate.Limiter

	mu          sync.Mutex
	entries     map[string]*builtinEntry
	limitDown   int64
	limitUp     int64
	sessionDown int64
	sessionUp   int64
	allTimeDown int64
	allTimeUp   int64
	dirty       bool
	lastFlush   time.Time
	closed      bool

	stopCh chan struct{}
	wg     sync.WaitGroup
}

// Compile-time checks for the engine and optional interfaces.
var (
	_ Engine            = (*BuiltinTorrent)(nil)
	_ ActiveLister      = (*BuiltinTorrent)(nil)
	_ AllLister         = (*BuiltinTorrent)(nil)
	_ Sessioner         = (*BuiltinTorrent)(nil)
	_ Controller        = (*BuiltinTorrent)(nil)
	_ TorrentController = (*BuiltinTorrent)(nil)
	_ TorrentInspector  = (*BuiltinTorrent)(nil)
	_ TorrentAdder      = (*BuiltinTorrent)(nil)
	_ TorrentFolders    = (*BuiltinTorrent)(nil)
	_ TorrentBulk       = (*BuiltinTorrent)(nil)
	_ ShareLimiter      = (*BuiltinTorrent)(nil)
	_ Mover             = (*BuiltinTorrent)(nil)
	_ io.Closer         = (*BuiltinTorrent)(nil)
)

// NewBuiltinTorrent starts an embedded BitTorrent engine and restores any
// torrents persisted in opts.StateDir.
func NewBuiltinTorrent(opts BuiltinOptions) (*BuiltinTorrent, error) {
	saveDir, err := checkBuiltinSaveDir(opts.SaveDir, opts.ConfigDir)
	if err != nil {
		return nil, err
	}
	stateDir := strings.TrimSpace(opts.StateDir)
	if stateDir == "" {
		return nil, errors.New("the built-in torrent engine needs a state folder")
	}
	if err := os.MkdirAll(filepath.Join(stateDir, builtinMetainfoFolder), 0o750); err != nil {
		return nil, fmt.Errorf("built-in torrent state folder: %w", err)
	}
	completion, err := storage.NewBoltPieceCompletion(stateDir)
	if err != nil {
		return nil, fmt.Errorf("built-in torrent completion store: %w", err)
	}

	lsdOff := opts.DisableLSD || opts.DisableDHT
	b := &BuiltinTorrent{
		saveDir:     saveDir,
		stateDir:    stateDir,
		configDir:   opts.ConfigDir,
		category:    opts.Category,
		others:      slices.Clone(opts.Others),
		keep:        opts.Keep,
		allowLocal:  opts.AllowLocal,
		dhtOff:      opts.DisableDHT,
		pexOff:      opts.DisablePEX,
		lsdOff:      lsdOff,
		sessionID:   randomSessionID(),
		completion:  completion,
		downLimiter: newLimiter(opts.LimitDown),
		upLimiter:   newLimiter(opts.LimitUp),
		entries:     map[string]*builtinEntry{},
		limitDown:   max(0, opts.LimitDown),
		limitUp:     max(0, opts.LimitUp),
		lastFlush:   time.Now(),
		stopCh:      make(chan struct{}),
	}

	st, err := b.loadState()
	if err == nil {
		b.allTimeDown = st.AllTimeDown
		b.allTimeUp = st.AllTimeUp
		if b.limitDown == 0 && st.LimitDown > 0 {
			b.limitDown = st.LimitDown
			applyRateLimit(b.downLimiter, b.limitDown)
		}
		if b.limitUp == 0 && st.LimitUp > 0 {
			b.limitUp = st.LimitUp
			applyRateLimit(b.upLimiter, b.limitUp)
		}
	}

	defaultStore := b.newStorage(saveDir)
	b.defaultStorage = defaultStore

	cfg := torrent.NewDefaultClientConfig()
	cfg.DataDir = saveDir
	cfg.DefaultStorage = defaultStore
	cfg.Seed = true
	cfg.ListenPort = opts.ListenPort
	if opts.ListenHost != "" {
		host := opts.ListenHost
		cfg.ListenHost = func(string) string { return host }
	}
	cfg.NoDHT = opts.DisableDHT
	cfg.DisablePEX = opts.DisablePEX
	cfg.DisableUTP = opts.DisableUTP
	cfg.DisableIPv6 = opts.DisableIPv6
	cfg.DisableWebtorrent = true
	cfg.NoDefaultPortForwarding = opts.NoDefaultPortForwarding
	if !lsdOff {
		cfg.LocalServiceDiscovery = &torrent.LocalServiceDiscoveryConfig{}
	}
	cfg.DownloadRateLimiter = b.downLimiter
	cfg.UploadRateLimiter = b.upLimiter
	cfg.FailedAnnounceMinInterval = 15 * time.Second
	cfg.MetainfoSourcesTimeout = 15 * time.Second
	cfg.ExtendedHandshakeClientVersion = "HolyArrs/" + builtinVersion
	cfg.HTTPUserAgent = "HolyArrs/" + builtinVersion
	cfg.Slogger = slog.New(slog.NewTextHandler(log.Writer(), &slog.HandlerOptions{Level: slog.LevelWarn}))
	// Match DHT bootstrap node address families to each UDP socket so IPv4
	// DHT does not waste queries on IPv6 bootstrap addresses and vice versa.
	cfg.DhtStartingNodes = func(network string) dht.StartingNodesGetter {
		return func() ([]dht.Addr, error) {
			addrs, err := dht.GlobalBootstrapAddrs(network)
			if err != nil {
				return nil, err
			}
			return filterDHTAddrsByNetwork(network, addrs), nil
		}
	}
	var dial func(context.Context, string, string) (net.Conn, error)
	if opts.AllowLocal {
		dial = policyDial(outbound.NotMetadata)
	} else {
		dial = policyDial(outbound.PublicOnly)
	}
	cfg.HTTPDialContext = dial
	cfg.TrackerDialContext = dial

	cl, err := torrent.NewClient(cfg)
	if err != nil {
		_ = defaultStore.Close()
		_ = completion.Close()
		return nil, fmt.Errorf("starting built-in torrent engine: %w", err)
	}
	b.cl = cl
	if !opts.DisableDHT {
		b.loadDHTNodes()
	}

	for _, saved := range st.Torrents {
		if saved == nil || !releasename.ValidInfoHash(strings.ToLower(saved.Hash)) {
			continue
		}
		_ = b.restoreEntry(saved)
	}

	b.wg.Add(1)
	go b.tickLoop()
	return b, nil
}

// ListenPort returns the bound BitTorrent listen port (useful for loopback tests).
func (b *BuiltinTorrent) ListenPort() int {
	if b.cl == nil {
		return 0
	}
	return b.cl.LocalPort()
}

// Close flushes state, stops background tasks, announces stopped to trackers,
// and releases file and database handles cleanly.
func (b *BuiltinTorrent) Close() error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	close(b.stopCh)
	b.mu.Unlock()

	b.wg.Wait()

	b.mu.Lock()
	saveErr := b.saveStateLocked()
	stores := make([]storage.ClientImplCloser, 0, len(b.entries))
	for _, e := range b.entries {
		if e.store != nil {
			stores = append(stores, e.store)
			e.store = nil
		}
	}
	b.mu.Unlock()

	var errs []error
	if saveErr != nil {
		errs = append(errs, saveErr)
	}
	if b.cl != nil {
		if !b.dhtOff {
			b.saveDHTNodes()
		}
		errs = append(errs, b.cl.Close()...)
	}
	for _, st := range stores {
		if err := st.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if b.defaultStorage != nil {
		if err := b.defaultStorage.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if b.completion != nil {
		if err := b.completion.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Health verifies the engine is running and its save folder is writable.
func (b *BuiltinTorrent) Health(ctx context.Context) (Health, error) {
	if err := ctx.Err(); err != nil {
		return Health{}, err
	}
	if _, err := checkBuiltinSaveDirWritable(b.saveDir, b.configDir); err != nil {
		return Health{}, err
	}
	b.mu.Lock()
	closed := b.closed
	b.mu.Unlock()
	if closed || b.cl == nil {
		return Health{}, errors.New("the built-in torrent engine is stopped")
	}
	return Health{Version: builtinVersion, At: time.Now().UTC()}, nil
}

// Session returns a unique identifier for this run of the embedded engine.
func (b *BuiltinTorrent) Session(context.Context) (string, error) {
	return b.sessionID, nil
}

// Add starts (or adds stopped) a torrent from .torrent bytes or a magnet link.
func (b *BuiltinTorrent) Add(ctx context.Context, req AddRequest) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = b.category
	}
	if cat == "" {
		return "", ErrCategory
	}
	if _, err := checkCategory(cat, "builtin"); err != nil {
		return "", err
	}
	expected := strings.ToLower(strings.TrimSpace(req.InfoHash))
	if expected != "" && !releasename.ValidInfoHash(expected) {
		return "", errBadHash
	}
	if req.ReconcileOnly {
		if expected == "" || req.Skip[expected] {
			return "", ErrUncertain
		}
		b.mu.Lock()
		e, ok := b.entries[expected]
		sameCat := ok && sameCategory(e.Category, cat)
		b.mu.Unlock()
		if !sameCat {
			return "", errors.Join(ErrUncertain, ErrNotArrived)
		}
		return expected, nil
	}

	var (
		spec       *torrent.TorrentSpec
		rawTorrent []byte
		magnetLink string
		isPrivate  bool
		hash       string
	)
	if len(req.File) > 0 {
		raw := bytes.TrimRight(req.File, " \t\r\n")
		if !req.AllowLocal && !b.allowLocal {
			var err error
			if raw, err = safeTorrent(raw); err != nil {
				return "", err
			}
		}
		h, err := torrentFileHash(raw)
		if err != nil {
			return "", err
		}
		if expected != "" && expected != h {
			return "", errors.New("the torrent file does not match its info hash")
		}
		mi, err := loadMetainfoBytes(raw)
		if err != nil {
			return "", err
		}
		spec, err = torrent.TorrentSpecFromMetaInfoErr(mi)
		if err != nil {
			return "", err
		}
		hash, rawTorrent, isPrivate = h, raw, torrentPrivate(raw)
	} else if normMagnet, h, ok := normalizeMagnetURI(req.URL); ok {
		if expected != "" && expected != h {
			return "", errors.New("the magnet and the expected info hash do not match")
		}
		clean := normMagnet
		if !req.AllowLocal && !b.allowLocal {
			var err error
			if clean, _, err = safeMagnet(req.URL, false); err != nil {
				return "", err
			}
			// safeMagnet lowercases xt=, which breaks base32 in TorrentSpecFromMagnetUri.
			if normalized, _, ok := normalizeMagnetURI(clean); ok {
				clean = normalized
			}
		}
		var err error
		spec, err = torrent.TorrentSpecFromMagnetUri(clean)
		if err != nil {
			return "", fmt.Errorf("invalid magnet link: %w", err)
		}
		hash, magnetLink = h, clean
	} else if req.URL != "" {
		raw, err := fetchRelease(ctx, req.URL, req.AllowLocal || b.allowLocal, torrentFetchMax)
		if err != nil {
			return "", err
		}
		if !req.AllowLocal && !b.allowLocal {
			if raw, err = safeTorrent(raw); err != nil {
				return "", err
			}
		}
		h, err := torrentFileHash(raw)
		if err != nil {
			return "", err
		}
		if expected != "" && expected != h {
			return "", errors.New("the torrent file does not match its info hash")
		}
		mi, err := loadMetainfoBytes(raw)
		if err != nil {
			return "", err
		}
		spec, err = torrent.TorrentSpecFromMetaInfoErr(mi)
		if err != nil {
			return "", err
		}
		hash, rawTorrent, isPrivate = h, raw, torrentPrivate(raw)
	} else {
		return "", errors.New("a torrent file or magnet link is required")
	}

	if req.Skip[hash] {
		return "", errors.New("the torrent belongs to another download")
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return "", errors.New("the built-in torrent engine is stopped")
	}
	if existing, ok := b.entries[hash]; ok {
		sameCat := sameCategory(existing.Category, cat)
		b.mu.Unlock()
		if sameCat {
			return hash, nil
		}
		return "", errors.New("the torrent is already in the built-in engine in another category")
	}
	b.mu.Unlock()

	catDir := b.categoryDir(cat, req.SavePath)
	if err := os.MkdirAll(catDir, 0o755); err != nil {
		return "", fmt.Errorf("creating download folder %s: %w", catDir, err)
	}

	if len(rawTorrent) > 0 {
		if err := b.saveMetainfo(hash, rawTorrent); err != nil {
			return "", fmt.Errorf("saving torrent metadata: %w", err)
		}
	}

	store := b.newStorage(catDir)
	spec.Storage = store
	if req.Stopped {
		spec.DisallowDataDownload = true
		spec.DisallowDataUpload = true
	}

	t, _, err := b.cl.AddTorrentSpec(spec)
	if err != nil {
		_ = store.Close()
		return "", fmt.Errorf("adding torrent: %w", err)
	}

	name := strings.TrimSpace(req.Name)
	if t.Info() != nil && t.Name() != "" {
		name = t.Name()
	} else if name == "" && spec.DisplayName != "" {
		name = spec.DisplayName
	}
	if name == "" {
		name = hash
	}

	entry := &builtinEntry{
		Hash:      hash,
		Name:      name,
		Category:  cat,
		SaveDir:   catDir,
		Magnet:    magnetLink,
		Paused:    req.Stopped,
		AddedAt:   time.Now().UTC().Unix(),
		Trackers:  cloneTrackers(spec.Trackers),
		Private:   isPrivate,
		t:         t,
		store:     store,
		metaSaved: len(rawTorrent) > 0,
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		t.Drop()
		_ = store.Close()
		return "", errors.New("the built-in torrent engine is stopped")
	}
	b.entries[hash] = entry
	if entry.Paused {
		b.pauseEntryLocked(entry)
	} else {
		b.startEntryLocked(entry)
	}
	needsWatch := !entry.started || !entry.metaSaved
	_ = b.saveStateLocked()
	b.mu.Unlock()

	if needsWatch {
		b.watchInfo(entry)
	}
	return hash, nil
}

// List returns torrents in category, or all torrents when category is empty.
func (b *BuiltinTorrent) List(ctx context.Context, category string) ([]Job, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("the built-in torrent engine is stopped")
	}
	out := make([]Job, 0, len(b.entries))
	for _, e := range b.entries {
		if category == "" || sameCategory(e.Category, category) {
			out = append(out, b.jobLocked(e, false))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AddedAt < out[j].AddedAt || (out[i].AddedAt == out[j].AddedAt && out[i].ID < out[j].ID) })
	return out, nil
}

// ListAll returns every torrent held by the engine regardless of category.
func (b *BuiltinTorrent) ListAll(ctx context.Context) ([]Job, error) {
	return b.List(ctx, "")
}

// ListActive returns every unfinished torrent plus any torrent whose hash is in ids.
func (b *BuiltinTorrent) ListActive(ctx context.Context, ids []string) ([]Job, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[strings.ToLower(id)] = true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("the built-in torrent engine is stopped")
	}
	out := make([]Job, 0, len(b.entries))
	for h, e := range b.entries {
		j := b.jobLocked(e, false)
		if j.State != StateFinished || want[h] {
			out = append(out, j)
		}
	}
	return out, nil
}

// Get returns one torrent by info hash, with its file list populated.
func (b *BuiltinTorrent) Get(ctx context.Context, id string) (Job, error) {
	if err := ctx.Err(); err != nil {
		return Job{}, err
	}
	h, err := qbitHash(id)
	if err != nil {
		return Job{}, ErrNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.entries[h]
	if !ok {
		return Job{}, ErrNotFound
	}
	return b.jobLocked(e, true), nil
}

// Remove stops and forgets one torrent, optionally deleting its files safely.
func (b *BuiltinTorrent) Remove(ctx context.Context, id string, deleteFiles bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h, err := qbitHash(id)
	if err != nil {
		return ErrNotFound
	}

	var (
		target filesTarget
		why    string
		t      *torrent.Torrent
		st     storage.ClientImplCloser
	)

	b.mu.Lock()
	e, ok := b.entries[h]
	if !ok {
		b.mu.Unlock()
		return ErrNotFound
	}
	if deleteFiles {
		target, why = b.deleteTargetLocked(ctx, e)
	}
	t, st = e.t, e.store
	delete(b.entries, h)
	_ = b.saveStateLocked()
	b.mu.Unlock()

	if t != nil {
		t.Drop()
	}
	if st != nil {
		_ = st.Close()
	}
	_ = os.Remove(b.metainfoPath(h))

	if deleteFiles {
		if why == "" {
			why = target.remove()
		}
		if why != "" {
			logf("builtin: removed %s but kept its files: %s", h, why)
		}
	}
	return nil
}

func (b *BuiltinTorrent) newStorage(dir string) storage.ClientImplCloser {
	return storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir:   dir,
		PieceCompletion: sharedCompletion{b.completion},
		DisableMmap:     true,
		UsePartFiles:    g.Some(false),
	})
}

func (b *BuiltinTorrent) categoryDir(category, customSave string) string {
	// Manual adds may pass a subfolder already rooted under saveDir.
	if s := strings.TrimSpace(customSave); s != "" && absPath(s) {
		clean := filepath.Clean(s)
		if underAny(clean, []string{b.saveDir}) {
			return clean
		}
	}
	return filepath.Join(b.saveDir, category)
}
