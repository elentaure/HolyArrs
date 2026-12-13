package downloads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	btbencode "github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

type fakeTracker struct {
	mu     sync.Mutex
	events []string
	peers  map[string][]string
}

func startFakeTracker(t *testing.T) (*fakeTracker, string) {
	t.Helper()
	ft := &fakeTracker{peers: map[string][]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		ih := q.Get("info_hash")
		ev := q.Get("event")
		portStr := q.Get("port")
		port, _ := strconv.Atoi(portStr)
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))

		ft.mu.Lock()
		if ev != "" {
			ft.events = append(ft.events, ev)
		}
		if ev == "stopped" {
			var kept []string
			for _, p := range ft.peers[ih] {
				if p != addr {
					kept = append(kept, p)
				}
			}
			ft.peers[ih] = kept
		} else if port > 0 {
			found := false
			for _, p := range ft.peers[ih] {
				if p == addr {
					found = true
					break
				}
			}
			if !found {
				ft.peers[ih] = append(ft.peers[ih], addr)
			}
		}
		var compact bytes.Buffer
		for _, p := range ft.peers[ih] {
			host, ps, err := net.SplitHostPort(p)
			if err != nil {
				continue
			}
			ip := net.ParseIP(host).To4()
			pn, _ := strconv.Atoi(ps)
			if ip != nil && pn > 0 {
				compact.Write(ip)
				var pb [2]byte
				binary.BigEndian.PutUint16(pb[:], uint16(pn))
				compact.Write(pb[:])
			}
		}
		ft.mu.Unlock()

		resp := map[string]any{
			"interval": 60,
			"complete": 1,
			"peers":    compact.Bytes(),
		}
		b, _ := btbencode.Marshal(resp)
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return ft, srv.URL + "/announce"
}

func (f *fakeTracker) hasEvent(ev string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, got := range f.events {
		if got == ev {
			return true
		}
	}
	return false
}

// makeTestTorrent creates a multi-file payload directory inside seedCatDir and
// returns its .torrent bytes, lowercase hex info hash, and payload digest.
func makeTestTorrent(t *testing.T, seedCatDir, name, trackerURL string, private bool) (raw []byte, hash string, digests map[string][32]byte) {
	t.Helper()
	root := filepath.Join(seedCatDir, name)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		"episode1.mkv": bytes.Repeat([]byte("HOLYARRS-VIDEO-DATA-1234567890"), 3000),
		"episode2.mkv": bytes.Repeat([]byte("SECOND-EPISODE-BYTES-ABCDEFGH"), 2500),
	}
	digests = map[string][32]byte{}
	for fn, data := range files {
		if err := os.WriteFile(filepath.Join(root, fn), data, 0o644); err != nil {
			t.Fatal(err)
		}
		digests[fn] = sha256.Sum256(data)
	}
	info := metainfo.Info{PieceLength: 16 << 10, Name: name}
	if private {
		v := true
		info.Private = &v
	}
	if err := info.BuildFromFilePath(root); err != nil {
		t.Fatal(err)
	}
	infoBytes, err := btbencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	mi := metainfo.MetaInfo{
		Announce:  trackerURL,
		InfoBytes: infoBytes,
	}
	var buf bytes.Buffer
	if err := mi.Write(&buf); err != nil {
		t.Fatal(err)
	}
	raw = buf.Bytes()
	hash, err = torrentFileHash(raw)
	if err != nil {
		t.Fatal(err)
	}
	return raw, hash, digests
}

func newLoopbackBuiltin(t *testing.T, saveDir, stateDir, configDir string) *BuiltinTorrent {
	t.Helper()
	b, err := NewBuiltinTorrent(BuiltinOptions{
		SaveDir:                 saveDir,
		StateDir:                stateDir,
		ConfigDir:               configDir,
		Category:                "holyarrs",
		Others:                  []string{"movies", "shows"},
		Keep:                    func(context.Context) ([]string, error) { return nil, nil },
		AllowLocal:              true,
		ListenPort:              0,
		ListenHost:              "127.0.0.1",
		DisableDHT:              true,
		DisablePEX:              false,
		DisableUTP:              true,
		DisableIPv6:             true,
		NoDefaultPortForwarding: true,
	})
	if err != nil {
		t.Fatalf("NewBuiltinTorrent: %v", err)
	}
	return b
}

func builtinWaitUntil(t *testing.T, timeout time.Duration, fn func() bool, desc string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func TestBuiltinLoopbackDownloadAndRestartPersistence(t *testing.T) {
	ctx := context.Background()
	ft, trackerURL := startFakeTracker(t)

	cfgDir := t.TempDir()
	seedSave := t.TempDir()
	seedState := filepath.Join(cfgDir, "seed-state")
	leechSave := t.TempDir()
	leechState := filepath.Join(cfgDir, "leech-state")

	seedCat := filepath.Join(seedSave, "movies")
	raw, hash, digests := makeTestTorrent(t, seedCat, "Lab.Show.S01", trackerURL, false)

	seeder := newLoopbackBuiltin(t, seedSave, seedState, cfgDir)
	defer func() { _ = seeder.Close() }()
	leecher := newLoopbackBuiltin(t, leechSave, leechState, cfgDir)
	defer func() { _ = leecher.Close() }()

	if h, err := leecher.Health(ctx); err != nil || h.Version == "" {
		t.Fatalf("Health: %+v %v", h, err)
	}

	gotSeedHash, err := seeder.Add(ctx, AddRequest{File: raw, Category: "movies", AllowLocal: true})
	if err != nil || gotSeedHash != hash {
		t.Fatalf("seeder Add: %q %v", gotSeedHash, err)
	}
	// Let seeder verify its existing payload on disk.
	builtinWaitUntil(t, 10*time.Second, func() bool {
		j, err := seeder.Get(ctx, hash)
		return err == nil && j.State == StateFinished && j.Progress == 1
	}, "seeder completion")

	gotLeechHash, err := leecher.Add(ctx, AddRequest{File: raw, Category: "movies", AllowLocal: true})
	if err != nil || gotLeechHash != hash {
		t.Fatalf("leecher Add: %q %v", gotLeechHash, err)
	}
	if err := leecher.AddPeerAddr(hash, fmt.Sprintf("127.0.0.1:%d", seeder.ListenPort())); err != nil {
		t.Fatalf("AddPeerAddr: %v", err)
	}

	builtinWaitUntil(t, 15*time.Second, func() bool {
		j, err := leecher.Get(ctx, hash)
		return err == nil && j.State == StateFinished && j.Progress == 1
	}, "leecher download completion")

	// Verify downloaded bytes match byte-for-byte in the category subfolder.
	for fn, wantSum := range digests {
		gotBytes, err := os.ReadFile(filepath.Join(leechSave, "movies", "Lab.Show.S01", fn))
		if err != nil {
			t.Fatalf("read downloaded %s: %v", fn, err)
		}
		if sha256.Sum256(gotBytes) != wantSum {
			t.Fatalf("digest mismatch for %s", fn)
		}
	}

	// Verify no state files were written inside the download save directory.
	for _, forbidden := range []string{"state.json", "completion.db", ".torrent.bolt.db", "metainfo", "dht_nodes.json"} {
		if _, err := os.Stat(filepath.Join(leechSave, forbidden)); err == nil {
			t.Fatalf("state file %s leaked into SaveDir", forbidden)
		}
	}

	// Tick once to capture seeding time & ratio, then close both cleanly.
	seeder.tick(time.Now())
	leecher.tick(time.Now())
	seedBefore, err := seeder.Get(ctx, hash)
	if err != nil {
		t.Fatalf("seeder Get before restart: %v", err)
	}
	if seedBefore.Uploaded <= 0 || seedBefore.Ratio <= 0 {
		t.Errorf("expected positive uploaded/ratio on seeder, got uploaded=%d ratio=%v", seedBefore.Uploaded, seedBefore.Ratio)
	}

	if err := leecher.Close(); err != nil {
		t.Fatalf("leecher Close: %v", err)
	}
	if err := seeder.Close(); err != nil {
		t.Fatalf("seeder Close: %v", err)
	}

	// Wait briefly for stopped announce to arrive at local tracker.
	builtinWaitUntil(t, 3*time.Second, func() bool { return ft.hasEvent("stopped") }, "tracker stopped event")

	// Reopen both engines from StateDir and verify persistence across restart.
	seeder2 := newLoopbackBuiltin(t, seedSave, seedState, cfgDir)
	defer func() { _ = seeder2.Close() }()
	leecher2 := newLoopbackBuiltin(t, leechSave, leechState, cfgDir)
	defer func() { _ = leecher2.Close() }()

	seedAfter, err := seeder2.Get(ctx, hash)
	if err != nil {
		t.Fatalf("seeder2 Get: %v", err)
	}
	if seedAfter.Uploaded < seedBefore.Uploaded || seedAfter.Ratio <= 0 {
		t.Errorf("seeder upload/ratio lost across restart: before=%+v after=%+v", seedBefore, seedAfter)
	}
	leechAfter, err := leecher2.Get(ctx, hash)
	if err != nil {
		t.Fatalf("leecher2 Get: %v", err)
	}
	if leechAfter.Category != "movies" || leechAfter.State != StateFinished || leechAfter.Progress != 1 || leechAfter.DoneAt == 0 {
		t.Errorf("leecher state lost across restart: %+v", leechAfter)
	}
}

func TestBuiltinLoopbackMagnetDownload(t *testing.T) {
	ctx := context.Background()
	_, trackerURL := startFakeTracker(t)

	cfgDir := t.TempDir()
	seedSave := t.TempDir()
	leechSave := t.TempDir()

	raw, hash, digests := makeTestTorrent(t, filepath.Join(seedSave, "holyarrs"), "Magnet.Movie.2026", trackerURL, false)

	seeder := newLoopbackBuiltin(t, seedSave, filepath.Join(cfgDir, "s"), cfgDir)
	defer func() { _ = seeder.Close() }()
	leecher := newLoopbackBuiltin(t, leechSave, filepath.Join(cfgDir, "l"), cfgDir)
	defer func() { _ = leecher.Close() }()

	if _, err := seeder.Add(ctx, AddRequest{File: raw, Category: "holyarrs", AllowLocal: true}); err != nil {
		t.Fatalf("seeder Add: %v", err)
	}
	builtinWaitUntil(t, 10*time.Second, func() bool {
		j, err := seeder.Get(ctx, hash)
		return err == nil && j.State == StateFinished
	}, "seeder ready")

	magnet := fmt.Sprintf("magnet:?xt=urn:btih:%s&dn=Magnet.Movie.2026&tr=%s", hash, trackerURL)
	gotHash, err := leecher.Add(ctx, AddRequest{URL: magnet, Category: "holyarrs", AllowLocal: true})
	if err != nil || gotHash != hash {
		t.Fatalf("magnet Add: %q %v", gotHash, err)
	}
	_ = leecher.AddPeerAddr(hash, fmt.Sprintf("127.0.0.1:%d", seeder.ListenPort()))

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		j, err := leecher.Get(ctx, hash)
		if err == nil && j.State == StateFinished && j.Progress == 1 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	jFinal, jErr := leecher.Get(ctx, hash)
	if jErr != nil || jFinal.State != StateFinished || jFinal.Progress != 1 {
		peers, _ := leecher.Peers(ctx, hash)
		sPeers, _ := seeder.Peers(ctx, hash)
		t.Fatalf("magnet download did not complete: job=%+v err=%v leechPeers=%+v seedPeers=%+v", jFinal, jErr, peers, sPeers)
	}

	for fn, wantSum := range digests {
		gotBytes, err := os.ReadFile(filepath.Join(leechSave, "holyarrs", "Magnet.Movie.2026", fn))
		if err != nil {
			t.Fatalf("read magnet file %s: %v", fn, err)
		}
		if sha256.Sum256(gotBytes) != wantSum {
			t.Fatalf("magnet file digest mismatch for %s", fn)
		}
	}
	if _, err := os.Stat(leecher.metainfoPath(hash)); err != nil {
		t.Errorf("expected magnet metainfo to be saved to state dir: %v", err)
	}
}

func TestBuiltinPrivateTorrentCompliance(t *testing.T) {
	ctx := context.Background()
	ft, trackerURL := startFakeTracker(t)
	cfgDir := t.TempDir()
	saveDir := t.TempDir()

	raw, hash, _ := makeTestTorrent(t, filepath.Join(saveDir, "holyarrs"), "Private.Release", trackerURL, true)

	b := newLoopbackBuiltin(t, saveDir, filepath.Join(cfgDir, "st"), cfgDir)
	if _, err := b.Add(ctx, AddRequest{File: raw, Category: "holyarrs", AllowLocal: true}); err != nil {
		t.Fatalf("Add private: %v", err)
	}

	prop, err := b.Properties(ctx, hash)
	if err != nil {
		t.Fatalf("Properties: %v", err)
	}
	if prop.Private == nil || !*prop.Private {
		t.Fatalf("expected Private=true, got %v", prop.Private)
	}

	trackers, err := b.Trackers(ctx, hash)
	if err != nil {
		t.Fatalf("Trackers: %v", err)
	}
	for _, tr := range trackers {
		if tr.Fixed {
			if tr.Status != "disabled" {
				t.Errorf("private torrent fixed source %s should be disabled, got %q", tr.URL, tr.Status)
			}
			if !strings.Contains(tr.Message, "Private") {
				t.Errorf("private torrent fixed source %s message=%q", tr.URL, tr.Message)
			}
		}
	}

	builtinWaitUntil(t, 5*time.Second, func() bool { return ft.hasEvent("started") }, "private tracker started event")
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	builtinWaitUntil(t, 3*time.Second, func() bool { return ft.hasEvent("stopped") }, "private tracker stopped event")
}

func TestBuiltinControlsPrioritiesSpeedLimitsAndSafeDelete(t *testing.T) {
	ctx := context.Background()
	cfgDir := t.TempDir()
	saveDir := t.TempDir()
	stateDir := filepath.Join(cfgDir, "st")
	libDir := t.TempDir()

	raw, hash, _ := makeTestTorrent(t, filepath.Join(saveDir, "holyarrs"), "Control.Pack", "http://127.0.0.1:9/announce", false)

	keep := func(context.Context) ([]string, error) { return []string{libDir}, nil }
	b, err := NewBuiltinTorrent(BuiltinOptions{
		SaveDir: saveDir, StateDir: stateDir, ConfigDir: cfgDir,
		Category: "holyarrs", Keep: keep, AllowLocal: true,
		ListenHost: "127.0.0.1", DisableDHT: true, DisableUTP: true, DisableIPv6: true,
	})
	if err != nil {
		t.Fatalf("NewBuiltinTorrent: %v", err)
	}

	// Add stopped, verify paused state.
	if _, err := b.Add(ctx, AddRequest{File: raw, Category: "holyarrs", Stopped: true, AllowLocal: true}); err != nil {
		t.Fatalf("Add stopped: %v", err)
	}
	j, err := b.Get(ctx, hash)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if j.Detail != "pausedDL" && j.Detail != "pausedUP" {
		t.Fatalf("expected paused detail, got state=%q detail=%q", j.State, j.Detail)
	}

	// Check files and set priorities (skip file 0, high on file 1).
	fs, err := b.TorrentFiles(ctx, hash)
	if err != nil || len(fs) != 2 {
		t.Fatalf("TorrentFiles: %+v %v", fs, err)
	}
	if err := b.SetFilePriority(ctx, hash, []int{0}, 0); err != nil {
		t.Fatalf("SetFilePriority skip: %v", err)
	}
	if err := b.SetFilePriority(ctx, hash, []int{1}, 6); err != nil {
		t.Fatalf("SetFilePriority high: %v", err)
	}
	if err := b.SetFilePriority(ctx, hash, []int{0}, 3); !errors.Is(err, ErrFilePriority) {
		t.Fatalf("expected ErrFilePriority, got %v", err)
	}

	// Speed limits (global + per-torrent).
	if err := b.SetSpeedLimit(ctx, 512<<10, 256<<10); err != nil {
		t.Fatalf("SetSpeedLimit: %v", err)
	}
	if err := b.SetTorrentLimits(ctx, []string{hash}, 128<<10, 64<<10); err != nil {
		t.Fatalf("SetTorrentLimits: %v", err)
	}
	st, err := b.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.SpeedLimit != 512<<10 || st.UpLimit != 256<<10 || st.FreeSpace <= 0 {
		t.Errorf("unexpected Status: %+v", st)
	}

	// Resume, PauseAll, ResumeAll, SetCategory.
	if err := b.ResumeItem(ctx, hash); err != nil {
		t.Fatalf("ResumeItem: %v", err)
	}
	if err := b.PauseAll(ctx); err != nil {
		t.Fatalf("PauseAll: %v", err)
	}
	if err := b.SetCategory(ctx, hash, "shows"); err != nil {
		t.Fatalf("SetCategory: %v", err)
	}

	// Restart and verify priorities, limits, category and paused state persisted.
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	b2, err := NewBuiltinTorrent(BuiltinOptions{
		SaveDir: saveDir, StateDir: stateDir, ConfigDir: cfgDir,
		Category: "holyarrs", Keep: keep, AllowLocal: true,
		ListenHost: "127.0.0.1", DisableDHT: true, DisableUTP: true, DisableIPv6: true,
	})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = b2.Close() }()

	fs2, err := b2.TorrentFiles(ctx, hash)
	if err != nil || len(fs2) != 2 || fs2[0].Priority != 0 || fs2[1].Priority != 6 {
		t.Fatalf("priorities did not persist: %+v %v", fs2, err)
	}
	j2, err := b2.Get(ctx, hash)
	if err != nil {
		t.Fatalf("Get after reopen: %v", err)
	}
	if j2.Category != "shows" || j2.LimitDown != 128<<10 || j2.LimitUp != 64<<10 {
		t.Fatalf("metadata did not persist: %+v", j2)
	}

	// Remove with deleteFiles=false keeps payload on disk.
	payloadPath := filepath.Join(saveDir, "holyarrs", "Control.Pack")
	if err := b2.Remove(ctx, hash, false); err != nil {
		t.Fatalf("Remove keep files: %v", err)
	}
	if _, err := os.Stat(payloadPath); err != nil {
		t.Fatalf("expected files to stay when deleteFiles=false: %v", err)
	}

	// Re-add and remove with deleteFiles=true deletes payload but keeps category folder.
	if _, err := b2.Add(ctx, AddRequest{File: raw, Category: "holyarrs", Stopped: true, AllowLocal: true}); err != nil {
		t.Fatalf("re-Add: %v", err)
	}
	if err := b2.Remove(ctx, hash, true); err != nil {
		t.Fatalf("Remove deleteFiles=true: %v", err)
	}
	if _, err := os.Stat(payloadPath); !os.IsNotExist(err) {
		t.Fatalf("expected payload %s to be deleted, stat err=%v", payloadPath, err)
	}
	if fi, err := os.Stat(filepath.Join(saveDir, "holyarrs")); err != nil || !fi.IsDir() {
		t.Fatalf("category folder must not be deleted: %v", err)
	}
}

func TestBuiltinSaveDirValidationAndSettings(t *testing.T) {
	ctx := context.Background()
	cfgDir := t.TempDir()
	saveDir := t.TempDir()

	// Reject relative path, root dir, inside configDir, containing configDir.
	for _, bad := range []string{"", "relative/path", "/", cfgDir, filepath.Join(cfgDir, "downloads"), filepath.Dir(cfgDir)} {
		if _, err := checkBuiltinSaveDir(bad, cfgDir); !errors.Is(err, ErrBuiltinDir) {
			t.Errorf("checkBuiltinSaveDir(%q, %q): want ErrBuiltinDir, got %v", bad, cfgDir, err)
		}
	}
	if _, err := checkBuiltinSaveDirWritable(filepath.Join(saveDir, "does-not-exist"), cfgDir); !errors.Is(err, ErrBuiltinDir) {
		t.Errorf("missing folder: want ErrBuiltinDir, got %v", err)
	}
	if _, err := checkBuiltinSaveDirWritable(saveDir, cfgDir); err != nil {
		t.Errorf("valid writable folder rejected: %v", err)
	}

	// End-to-end Downloader settings: Add, Change, CheckTyped, seed goal, readOnlyWrap.
	s, err := database.Open(cfgDir, database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	ratio := 1.5
	mins := 60
	d, err := Add(ctx, s, nil, Input{
		Name:         "Built-in",
		Adapter:      "builtin",
		URL:          saveDir,
		AfterSeeding: &SeedingChoice{Remove: true, Ratio: &ratio, Minutes: &mins, DeleteFiles: true},
	}, domain.System)
	if err != nil {
		t.Fatalf("Add builtin downloader: %v", err)
	}
	if d.Protocol != "torrent" || d.Adapter != "builtin" || d.URL != filepath.Clean(saveDir) {
		t.Fatalf("unexpected saved downloader: %+v", d)
	}
	if why := seedingDone(d, Job{State: StateFinished, Progress: 1, Detail: "stalledUP", Ratio: 1.6}); !strings.Contains(why, "ratio goal") {
		t.Errorf("expected ratio goal match, got %q", why)
	}
	if why := seedingDone(d, Job{State: StateFinished, Progress: 1, Detail: "stalledUP", SeedingTime: 3600}); !strings.Contains(why, "minute goal") {
		t.Errorf("expected minute goal match, got %q", why)
	}

	m := &Manager{Store: s, ConfigDir: cfgDir}
	defer func() { _ = m.Close() }()
	if _, h, err := m.CheckTyped(ctx, d, Input{Name: d.Name, Adapter: "builtin", URL: saveDir}); err != nil || h.Version == "" {
		t.Fatalf("CheckTyped valid: %+v %v", h, err)
	}
	if _, _, err := m.CheckTyped(ctx, d, Input{Name: d.Name, Adapter: "builtin", URL: filepath.Join(cfgDir, "bad")}); !errors.Is(err, ErrBuiltinDir) {
		t.Fatalf("CheckTyped config overlap: want ErrBuiltinDir, got %v", err)
	}
	if saved, kept := m.LearnSaveRoot(ctx, d, domain.System); len(kept) != 1 || len(saved.PathMap) != 1 || saved.PathMap[0].Ours != filepath.Clean(saveDir) {
		t.Fatalf("LearnSaveRoot: kept=%v map=%+v", kept, saved.PathMap)
	}

	// Verify readOnlyWrap preserves BuiltinTorrent's optional interface shape.
	ro := readOnly(&BuiltinTorrent{})
	if shapeOf(ro) != shapeOf(&BuiltinTorrent{}) {
		t.Errorf("readOnlyWrap shape mismatch for BuiltinTorrent")
	}
}

func TestBuiltinMagnetBase32AndStoppedMetadata(t *testing.T) {
	ctx := context.Background()
	_, trackerURL := startFakeTracker(t)

	cfgDir := t.TempDir()
	seedSave := t.TempDir()
	leechSave := t.TempDir()

	raw, hash, digests := makeTestTorrent(t, filepath.Join(seedSave, "holyarrs"), "Base32.Stopped.Show", trackerURL, false)
	hashBytes, err := hex.DecodeString(hash)
	if err != nil {
		t.Fatal(err)
	}
	b32 := base32.StdEncoding.EncodeToString(hashBytes)
	rawMagnet := fmt.Sprintf("magnet:?xt=urn:btih:%s&dn=Base32.Stopped.Show&tr=%s", b32, trackerURL)
	// safeMagnet lowercases xt=, reproducing what grab_send does before Add.
	cleanedMagnet, _, err := safeMagnet(rawMagnet, true)
	if err != nil {
		t.Fatalf("safeMagnet: %v", err)
	}

	seeder := newLoopbackBuiltin(t, seedSave, filepath.Join(cfgDir, "s"), cfgDir)
	defer func() { _ = seeder.Close() }()
	leecher := newLoopbackBuiltin(t, leechSave, filepath.Join(cfgDir, "l"), cfgDir)
	defer func() { _ = leecher.Close() }()

	if _, err := seeder.Add(ctx, AddRequest{File: raw, Category: "holyarrs", AllowLocal: true}); err != nil {
		t.Fatalf("seeder Add: %v", err)
	}
	builtinWaitUntil(t, 10*time.Second, func() bool {
		j, err := seeder.Get(ctx, hash)
		return err == nil && j.State == StateFinished
	}, "seeder ready")

	// Add the lowercased base32 magnet STOPPED (as season-pack windowing does).
	gotHash, err := leecher.Add(ctx, AddRequest{URL: cleanedMagnet, Category: "holyarrs", Stopped: true, AllowLocal: true})
	if err != nil || gotHash != hash {
		t.Fatalf("stopped base32 magnet Add: %q %v", gotHash, err)
	}
	_ = leecher.AddPeerAddr(hash, fmt.Sprintf("127.0.0.1:%d", seeder.ListenPort()))

	// Metadata must arrive even while Stopped, without downloading payload bytes.
	builtinWaitUntil(t, 10*time.Second, func() bool {
		fs, err := leecher.TorrentFiles(ctx, hash)
		return err == nil && len(fs) == 2
	}, "stopped magnet metadata")

	jPaused, err := leecher.Get(ctx, hash)
	if err != nil {
		t.Fatalf("Get paused: %v", err)
	}
	if jPaused.State != StatePaused || jPaused.Progress != 0 {
		t.Fatalf("expected paused with 0 progress after metadata, got %+v", jPaused)
	}

	// Clearing speed limits to 0 must keep a non-zero burst on the limiters.
	if err := leecher.SetSpeedLimit(ctx, 128<<10, 128<<10); err != nil {
		t.Fatalf("SetSpeedLimit set: %v", err)
	}
	if err := leecher.SetSpeedLimit(ctx, 0, 0); err != nil {
		t.Fatalf("SetSpeedLimit clear: %v", err)
	}
	if leecher.downLimiter.Burst() <= 0 || leecher.upLimiter.Burst() <= 0 {
		t.Fatalf("clearing speed limit zeroed burst: down=%d up=%d", leecher.downLimiter.Burst(), leecher.upLimiter.Burst())
	}

	// Resuming must finish the download cleanly.
	if err := leecher.ResumeItem(ctx, hash); err != nil {
		t.Fatalf("ResumeItem: %v", err)
	}
	_ = leecher.AddPeerAddr(hash, fmt.Sprintf("127.0.0.1:%d", seeder.ListenPort()))
	builtinWaitUntil(t, 15*time.Second, func() bool {
		j, err := leecher.Get(ctx, hash)
		return err == nil && j.State == StateFinished && j.Progress == 1
	}, "resumed base32 magnet download")

	for fn, wantSum := range digests {
		gotBytes, err := os.ReadFile(filepath.Join(leechSave, "holyarrs", "Base32.Stopped.Show", fn))
		if err != nil {
			t.Fatalf("read file %s: %v", fn, err)
		}
		if sha256.Sum256(gotBytes) != wantSum {
			t.Fatalf("digest mismatch for %s", fn)
		}
	}
}
