// Command holyarrs runs the HolyArrs server.
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/HolyArrs/holyarrs/app/backend/internal/arrapi"

	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/alerts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/music"
	"github.com/HolyArrs/holyarrs/app/backend/internal/plugins"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/backups"
	"github.com/HolyArrs/holyarrs/app/backend/internal/requests"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/downloads"
	"github.com/HolyArrs/holyarrs/app/backend/internal/health"
	"github.com/HolyArrs/holyarrs/app/backend/internal/importer"

	"github.com/HolyArrs/holyarrs/app/backend/internal/library"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/parts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediaservers"
	"github.com/HolyArrs/holyarrs/app/backend/internal/metadata"
	"github.com/HolyArrs/holyarrs/app/backend/internal/migrate"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"

	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/files"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/jobs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/logs"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/startup"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
)

// serve runs HolyArrs until ctx ends or a restart is asked for.
func serve(ctx context.Context, c config, o runOpts) error {
	registerHooks()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	reg := o.reg
	if reg == nil {
		reg = jobs.NewRegistry()
	}
	jobs.SetDefault(reg)
	database.SetEventGuard(jobs.Guard)
	const notStarted = "Safe mode: not started. Restart without safe mode to turn it on."
	if err := os.MkdirAll(c.ConfigDir, 0o750); err != nil {
		return err
	}
	// The app log for the log viewer: every line also goes to a capped
	// file in the config folder, secrets masked; the program output (docker
	// logs) is masked the same way.
	applogs, err := logs.Open(filepath.Join(c.ConfigDir, "logs"))
	if err != nil {
		if nw := database.NotWritable(c.ConfigDir, err); nw != nil {
			return refuseEarly(ctx, c, nw)
		}
		return fmt.Errorf("log folder: %w", err)
	}
	defer applogs.Close()
	prevOut := log.Writer()
	log.SetOutput(io.MultiWriter(applogs.Mask(prevOut), applogs))
	defer log.SetOutput(prevOut)
	if err := os.Remove(filepath.Join(c.ConfigDir, safeNextFile)); err == nil {
		log.Printf("holyarrs: this start is in safe mode, as asked for with restart in safe mode; the next start is normal")
		c.SafeMode = true
	}
	// Every background loop is added to the parts Control, which starts it
	// under the supervisor once its part is on (and not in safe mode when
	// optional), and stops and starts it when a part or the stage is
	// switched.
	pc := &parts.Control{Reg: reg, SafeMode: c.SafeMode}
	loop := func(l jobs.Loop) {
		if o.wrap != nil {
			l = o.wrap(l)
		}
		pc.Add(l, false)
	}
	optional := func(l jobs.Loop) {
		if o.wrap != nil {
			l = o.wrap(l)
		}
		pc.Add(l, true)
	}
	if c.SafeMode {
		log.Printf("holyarrs: SAFE MODE: only the core runs (sign-in, the Library, settings, backups, health); schedules, searches, downloads, imports, subtitles and Requests check are off")
	}
	// The lock tells tools that change a stopped config folder (holyarrs-demo)
	// that HolyArrs runs here; the system drops it when the process ends.
	unlock, err := files.LockDir(c.ConfigDir)
	if err != nil {
		if nw := database.NotWritable(c.ConfigDir, err); nw != nil {
			return refuseEarly(ctx, c, nw)
		}
		return fmt.Errorf("config folder %s: %w", c.ConfigDir, err)
	}
	defer unlock()
	// Listen first, so a long update of the data still answers healthz
	// (alive) and shows a short page; the real API takes over once ready.
	swap := &swapHandler{}
	var updating atomic.Bool
	swap.set(webserver.UnderURLBase(c.URLBase, startingHandler(&updating)))
	srv := newServer(c.Addr, swap)
	ln, err := net.Listen("tcp", c.Addr)
	if err != nil {
		return err
	}
	arrapi.SetListenAddr(ln.Addr().String()) // hooks never call HolyArrs itself
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	defer srv.Close()
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sh)
	}()
	// A backup or restore upload cut off by a stop or kill left copies of
	// the databases behind; none is valid after a restart.
	if n, err := backups.CleanLeftovers(c.ConfigDir); err != nil {
		log.Printf("backup: could not remove all of an unfinished backup: %v", err)
	} else if n > 0 {
		log.Printf("backup: removed what an unfinished backup or restore left behind, %d MB freed", (n+1<<20-1)>>20)
	}
	if _, err := backups.ApplyStaged(c.ConfigDir); err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	s, err := database.Open(c.ConfigDir, database.Options{OnUpdating: func() { updating.Store(true) }, CacheKiB: startup.LowMemoryPick(0, 4000), ReaderCacheKiB: startup.LowMemoryPick(0, 2000),
		WriteCap: startup.WriteCap()})
	if err != nil {
		if !needsPerson(err) {
			return err
		}
		// Let holyarrs restore work while this page shows; nothing here
		// touches the data any more.
		unlock()
		// Exiting would only restart into the same refusal: keep saying
		// what is wrong until a person stops the app.
		log.Printf("holyarrs: not started: %v", err)
		// Older than the data: the page may offer to put back the data
		// from before the update; once it has, stop so the app starts on it.
		putBackDone := make(chan struct{})
		swap.set(webserver.UnderURLBase(c.URLBase, refusedHandler(c.ConfigDir, err, putBackDone)))
		select {
		case <-ctx.Done():
			return err
		case <-putBackDone:
			return errRestart
		}
	}
	defer s.Close()
	pc.Store = s
	unmapped := health.UnmappedConfig(c.ConfigDir)
	if w := unmappedConfigWarning(c.ConfigDir, unmapped); w != "" {
		log.Printf("holyarrs: %s", w)
	}
	if err := pc.Load(ctx); err != nil {
		return fmt.Errorf("part switches: %w", err)
	}
	// A base saved in Settings is used when the start setting is left
	// unset or blank; HOLYARRS_URL_BASE=/ forces none.
	if strings.TrimSpace(os.Getenv(webserver.URLBaseEnv)) == "" && !c.urlBaseFlag && c.URLBase == "" {
		if saved := webserver.SavedURLBase(ctx, s.Read()); saved != "" {
			c.URLBase = saved
			log.Printf("holyarrs: URL base %s (saved in Settings)", saved)
		}
	}
	if off := pc.Off(); len(off) > 0 && !c.SafeMode {
		log.Printf("holyarrs: parts turned off: %v", off)
	}
	if o.parts != nil {
		o.parts(pc)
	}
	if o.store != nil {
		o.store(s)
	}
	// The loops end before the store closes; one stuck in code that ignores
	// its context is left behind after a while so the app still stops.
	defer func() {
		stop()
		done := make(chan struct{})
		go func() { reg.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			log.Printf("supervisor: a background loop did not stop in time")
		}
	}()
	// A master key that does not match needs a person, like the refusals
	// above: keep a plain page up instead of exiting into a restart loop.
	hold := func(err error) error {
		log.Printf("holyarrs: not started: %v", err)
		swap.set(webserver.UnderURLBase(c.URLBase, failedHandler(publicReason(err))))
		<-ctx.Done()
		return err
	}
	keyRefused := func(err error) error {
		if !keyNeedsPerson(err) {
			return err
		}
		return hold(err)
	}
	named := os.Getenv(secrets.EnvKeyFile)
	key, err := secrets.LoadKey(c.ConfigDir, named)
	if err != nil {
		// Other errors (the database check, making a new key) may pass:
		// exit as before, so the restart policy tries again.
		if !keyNeedsPerson(err) {
			return err
		}
		return holdForKey(ctx, swap, c, named, err)
	}
	vault, err := openVault(ctx, s, key)
	if err != nil {
		return keyRefused(err)
	}
	if n, err := vault.MigratePlaintext(ctx); err != nil {
		return fmt.Errorf("encrypting stored secrets: %w", err)
	} else if n > 0 {
		log.Printf("secrets: encrypted %d secrets that were stored in the clear", n)
	}
	// Not fatal: a Source left as it was still works.
	if n, err := sources.HidePathKeys(ctx, s, vault); err != nil {
		log.Printf("secrets: moving rss passkeys into the vault: %v", err)
	} else if n > 0 {
		log.Printf("secrets: moved the passkeys of %d rss Sources into the vault", n)
	}
	// Every value the vault stores is masked before the save returns; the
	// minute loop is a safety net that also masks, in the files, values
	// changed or removed by any code path before the vault forgets them.
	vault.OnPut = applogs.AddSecret
	refreshLogSecrets := func(ctx context.Context) error { return applogs.Sync(ctx, vault) }
	if err := refreshLogSecrets(ctx); err != nil {
		return fmt.Errorf("log masking: %w", err)
	}
	loop(jobs.Loop{Name: "log_secrets", Label: "Log masking", Every: time.Minute, Run: refreshLogSecrets})
	bm := &backups.Manager{Store: s, Dir: c.ConfigDir, Version: version, CheckKey: func(p string) error { return secrets.CheckFile(p, key) },
		Key: key, KeyFromEnv: os.Getenv(secrets.EnvKeyFile) != "", Stop: ctx}
	if _, err := bm.AdoptMigrationCopies(); err != nil {
		log.Printf("backup: %v", err)
	}
	if err := bm.AfterStart(ctx); err != nil {
		return err
	}
	loop(jobs.Loop{Name: "backups", Label: "Backups", Every: 10 * time.Minute, Deadline: 2 * time.Hour, Run: bm.Pass})
	if err := ensure(ctx, s, c); err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	// After ensure, so folders added from the environment on a first start
	// are checked too.
	logFolderCheck(ctx, s.Read(), c.SavePath, c.ConfigDir)
	hub := webserver.NewLiveHub(webserver.LiveOptions{Merge: downloads.MergePatch})
	phooks := newPluginHooks()
	accounts.PluginHandsOff = func() bool { return parts.HandsOff(context.Background(), s.Read()) }
	hub.Tap(phooks.Publish)
	srv.RegisterOnShutdown(hub.Close)
	pools := jobs.DefaultPools
	if c.SafeMode {
		pools = map[jobs.Pool]int{jobs.PoolCore: jobs.DefaultPools[jobs.PoolCore]}
	}
	q := jobs.New(s, jobs.Options{Pools: pools, OnChange: func(j domain.Job) {
		hub.Publish("job", map[string]any{"id": j.ID, "kind": j.Kind, "state": j.State, "progress": j.Progress})
	}})
	// Jobs of a part that is off wait in the queue.
	q.SetGate(pc)
	pc.Jobs = q
	enqueue := func(ctx context.Context, kind string, subj domain.Subject, params map[string]any, key string) {
		if _, _, err := q.Enqueue(ctx, kind, &subj, params, key, domain.System); err != nil {
			log.Printf("queue %s: %v", kind, err)
		}
	}
	// Your own traits go to the judge before anything is judged.
	if err := library.LoadOwnTraits(ctx, s); err != nil {
		return fmt.Errorf("own traits: %w", err)
	}
	dm := &downloads.Manager{ClockGuard: true, Store: s, Live: hub, SavePath: c.SavePath, ConfigDir: c.ConfigDir,
		Link: func(ctx context.Context, rel domain.Release) (string, error) {
			return sources.GrabLink(ctx, s, vault, rel)
		},
		SourceTransport: func(ctx context.Context, src domain.Source) (http.RoundTripper, error) {
			cfg, err := sources.ConfigFor(ctx, src, vault)
			if err != nil {
				return nil, err
			}
			return sources.Transport(cfg), nil
		},
		SourceHeader: sources.FileHeaders(vault),
		FromVault:    vault.Get, PluginEngine: pluginDownloader(phooks)}
	// Background download reader: one reader per Downloader inside the
	// "downloads" loop; the Manager and the Downloads view read its snapshots.
	dls := &downloads.Sync{Store: &downloads.Store{}, DB: s, Manager: dm, Lines: downloads.TorrentLines}
	dm.Sync = dls
	importer.SetDataDir(s.Dir())
	im := &importer.Importer{Store: s, Live: hub, SavePath: c.SavePath}
	// Links placed by a path pair stay Library files after a restart.
	if drs, err := database.Select[domain.Downloader](ctx, s.Read(), "downloaders", "1 = 1"); err == nil {
		importer.NoteLinkPairs(drs)
	}
	// Safe mode holds every part's work already; it says nothing about Sources.
	sourcesOn := func() bool { return c.SafeMode || pc.On(parts.Sources) }
	sr := &sources.Searcher{Store: s, Live: hub, Secrets: vault, Queue: q, PackReady: dm.PackReady, HasDownloader: dm.HasDownloader, DeadRoutes: dm.DeadRoutes, SettleGone: dm.SettleGone, SourcesOn: sourcesOn, SendOutside: sendOutside(dm), SendWait: 20 * time.Second, OnChosen: func(ctx context.Context, slotID, releaseID int64) {
		enqueue(ctx, downloads.KindGrab, domain.Subject{Type: "slot", ID: slotID}, map[string]any{"release_id": releaseID}, downloads.GrabKey(slotID, releaseID))
	}}
	// A rejected Import turned its Release down: remove the Download from
	// its Downloader (when failed downloads are removed) and search that
	// Slot again. The Download comes from the importer, since the Slot no
	// longer names it by the time the rejection is reported.
	im.OnDownloadRejected = func(ctx context.Context, downloadID int64) {
		if err := dm.Discard(ctx, downloadID); err != nil {
			log.Printf("remove rejected download %d: %v", downloadID, err)
		}
	}
	im.OnRejected = func(ctx context.Context, slotID int64) {
		enqueue(ctx, jobs.KindSearchSlot, domain.Subject{Type: "slot", ID: slotID}, nil, fmt.Sprintf("search_slot:%d", slotID))
	}
	// A finished Import: clear a Usenet download out of its Downloader, and
	// move a torrent to its category after import. ClearFinished acts only on
	// Usenet, so the two never meet.
	im.OnImported = func(ctx context.Context, downloadID int64) {
		dm.ClearFinished(ctx, downloadID)
		dm.MoveAfterImport(ctx, downloadID)
	}
	// An upgrade replaced Library files: the torrents that gave them (including
	// cross-seeds and adopted files) may move to their category for replaced torrents.
	im.OnReplacedFiles = wireReplaced(dm)
	// Another app took a download's files before its import: a Library
	// rescan links the copy that app placed in the Title's folder (one found
	// movie video, or episode files by their numbers).
	im.OnFilesGone = func(ctx context.Context, _ int64) {
		if _, _, err := q.Enqueue(ctx, library.KindRescan, nil, nil, library.KindRescan, domain.System); err != nil {
			log.Printf("queue %s: %v", library.KindRescan, err)
		}
	}
	// Finished Usenet files move into the Library unless HolyArrs may not
	// change that Downloader.
	im.MayMove = func(d domain.Downloader) bool { return !downloads.ReadOnlyFor(d) }
	library.MayMove = im.MayMove
	// A failed Download: search its Slot for the next Release (a failed
	// season pack: one season search for its episodes).
	dm.OnFailed = func(ctx context.Context, slotID int64) {
		if err := sr.QueueAfterFailure(ctx, slotID, domain.System); err != nil {
			log.Printf("search after a failed download: %v", err)
		}
	}
	// A send that failed on the Downloader's side is sent again, or picked
	// again, once that Downloader answers.
	dm.Resend = func(ctx context.Context, slotID, releaseID int64) error {
		return sr.Resend(ctx, slotID, releaseID, domain.System)
	}
	wireImports(dm, q)
	sr.Register(q)
	q.ProbeSchedule(jobs.KindFeedCheck, sr.ProbeFeed)
	q.ProbeSchedule(jobs.KindGrabHeld, sr.ProbeGrabHeld)
	q.Handle(downloads.KindGrab, dm.HandleGrab)
	// An ask turns Ready right after its import, not on the next 30 s ready
	// check: the Requests card would drop from Importing back to Processing.
	var readyCheck atomic.Pointer[requests.Service]
	q.Handle(importer.KindImport, func(ctx context.Context, r *jobs.Run) error {
		err := im.HandleJob(ctx, r)
		if w := readyCheck.Load(); err == nil && w != nil {
			if _, err := w.CheckReady(ctx); err != nil {
				log.Printf("requests: ready check after an import: %v", err)
			}
		}
		return err
	})
	hosted, err := metadata.NewHosted(vault)
	if err != nil {
		return fmt.Errorf("metadata server: %w", err)
	}
	// A stand-in YouTube and a quicker trailer pass (browser tests only).
	if err := metadata.TrailerStandIns(); err != nil {
		return err
	}
	// Your own keys: the kept music packages stop syncing, so MusicBrainz answers.
	hosted.Service.PackagesOff = hosted.Modes.Direct
	hosted.Disk = metadata.LookupCache{Store: s}
	hosted.Modes.LoadMode(ctx, s.Read())
	// "Count this install" is set before the Job queue starts: a Job's
	// request must not go out counted after the owner switched it off.
	hosted.Gate.SetCountryCount(health.CountInstall(ctx, s.Read()))
	var md metadata.Provider = hosted.TMDB()
	showMD := showSources(vault, hosted)
	directMusic := ownMusic(s, version, hosted)
	artistMD := hosted.Service.Artists(directMusic)
	// Tests with a configured stand-in can use it in server mode as well.
	if os.Getenv("HOLYARRS_MUSICBRAINZ_URL") != "" {
		artistMD = musicSource(s, version)
	}
	pictures := artistImages()
	// Own keys mode uses Deezer and Wikipedia directly. The developer
	// stand-in also overrides the metadata server's profile lookups.
	serverDeezer, serverDeezerAlbum, serverBio := hosted.Service.MusicDeezerArtist, hosted.Service.MusicDeezerAlbum, hosted.Service.MusicArtistBio
	if pictures != nil {
		serverDeezer, serverDeezerAlbum, serverBio = nil, nil, nil
	}
	musicSources := ownPictures(musicDeps(hosted.Service, serverDeezer, serverDeezerAlbum, serverBio), hosted, version)
	// Pictures come from public addresses only; a picture stand-in named
	// by HOLYARRS_DEEZER_URL (tests) may be on this machine.
	artworkHTTP := library.ArtworkClient()
	if env := os.Getenv("HOLYARRS_DEEZER_URL"); env != "" && env != "off" {
		artworkHTTP = &http.Client{Timeout: 20 * time.Second, Transport: http.DefaultTransport}
	}
	// The metadata server's picture addresses ride its pooled connection.
	if u, err := url.Parse(hosted.Service.Base()); err == nil {
		artworkHTTP.Transport = metadata.HostRoute{Host: u.Host, Via: hosted.Transport, Rest: artworkHTTP.Transport}
	}
	if pictures != nil {
		pictures.UserAgent = metadata.UserAgentFor(version)
	}
	sources.UserAgent = "HolyArrs/" + version
	library.UseSubtitleNames(subtitles.Names{})
	sr.SearchMovies = md.Search
	lib := &library.Service{Store: s, Queue: q, Metadata: md, Live: hub, SavePath: c.SavePath, ArtistImages: pictures,
		OwnArt:      library.OwnMusicArt{Enabled: hosted.Modes.Direct, Artists: directMusic, Deezer: musicSources.OwnPictures},
		ImageServer: hosted.Service.Base() + "/v1/img",
		Artwork: &library.ArtworkCache{Dir: filepath.Join(c.ConfigDir, "artwork"), Allowed: library.PictureSources(hosted.Service.Base()),
			HTTP: artworkHTTP, OwnMusic: hosted.Modes.Direct, Fallback: library.TMDBPassThrough(hosted.Service.Base())}}
	lib.OwnedOn = func(ctx context.Context, kind string, ids map[string]string) ([]string, error) {
		return mediaservers.OwnedOn(ctx, s.Read(), kind, ids)
	}
	// An upgrade whose folder pattern holds file words renames its folder.
	cleared := im.OnImported
	im.OnImported = func(ctx context.Context, downloadID int64) {
		cleared(ctx, downloadID)
		lib.FollowFolderAfterImport(ctx, downloadID)
	}
	// TMDB copies are kept at most six months (TMDB's rule).
	go lib.Artwork.KeepTMDBFresh(ctx)
	lib.Shows = showMD
	lib.EpisodeGroups = hosted.TMDB()
	lib.OMDb, lib.TraktRatings = omdbSource(hosted), traktRatings(vault)
	lib.AnimeNames = func(ctx context.Context, kind, tmdbID, name string) []string {
		by := "tmdb_tv"
		if kind == "movie" {
			by = "tmdb_movie"
		}
		m, err := hosted.Service.AnimeMap(ctx, by, tmdbID)
		if err != nil {
			return nil
		}
		return m.AltNames(name)
	}
	lib.Artists, lib.DownloadRunning, lib.UnlinkDownloads = artistMD, downloads.RunningTx, downloads.UnlinkTitleTx
	library.SetPendingDownloads(downloads.PendingDownloads(s.Read())) // storage groups count what running downloads will take
	lib.Register(q)
	startLibraryChores(ctx, lib, q)
	// Moves from the old apps: a part that is off is left out; safe mode refuses them at the API.
	mover := &migrate.Mover{Store: s, Library: lib, Queue: q, Secrets: vault, PartOn: func(p string) bool { return !c.SafeMode && pc.On(parts.Part(p)) }}
	mover.Register(q)
	go migrate.SweepTemp(os.TempDir(), time.Now()) // backup copies a stop cut off are removed
	// A move or undo whose Job a crash left behind is failed, so it never
	// blocks the next one; one whose Job is still there resumes.
	if err := mover.Recover(ctx); err != nil {
		log.Printf("moves cut off by a stop: %v", err)
	}
	if c.SafeMode {
		log.Printf("safe mode: renames cut off by a stop are finished on the next normal start")
	} else if n, err := lib.RecoverRenames(ctx, domain.System); err != nil || n > 0 {
		log.Printf("renames cut off by a stop: %d finished, error %v", n, err)
	}
	ol := &requests.OutsideLists{Store: s, Queue: q, Library: lib, Metadata: md, TMDBRoute: hosted.ListRoute, Asks: readyCheck.Load, RequestsOn: func() bool { return pc.On(parts.Wishlist) }, TraktAuth: traktAuth(vault), SimklAuth: &metadata.SimklAuth{Secrets: vault, Base: os.Getenv("HOLYARRS_SIMKL_URL")}, TraktBase: os.Getenv("HOLYARRS_TRAKT_URL"),
		MDBListBase: os.Getenv(metadata.EnvMDBListURL), MDBListSite: os.Getenv("HOLYARRS_MDBLIST_SITE_URL"), MDBListKey: hosted.KeyReader(metadata.KeyMDBList)} // TraktAuth gives the Trakt key
	ol.Register(q)
	q.ProbeSchedule(requests.OutsideListSync, ol.ProbeSync)
	he := &health.Engine{Store: s, Version: version, StartedAt: time.Now(), UnreadUserLists: func(ctx context.Context) map[string]string { return accounts.UnreadUserLists(ctx, s.Read()) }, ConfigUnmapped: unmapped, ConfigDir: c.ConfigDir, Publish: func(topic string, data any) { hub.Publish(topic, data) },
		Backups: backupsHealth(bm), SourcesOn: sourcesOn, SavePath: c.SavePath}
	uc := newUpdateChecker(s)
	switching := wireInstaller(c, s, uc, stop)
	WireUpdateChecks(he, uc)
	he.Register(q)
	// A Source or Downloader that answers again clears its Health row at once.
	sr.OnRecovered = func(ctx context.Context) { he.Recovered(ctx, "source") }
	dm.OnAnswering = func(ctx context.Context) { he.Recovered(ctx, "downloader") }
	// History clean-up: once a day, old Events past their keep time.
	q.Handle(database.KindCleanHistory, func(ctx context.Context, r *jobs.Run) error {
		n, err := s.PruneEvents(ctx, database.ReadHistoryKeep(ctx, s.Read()), time.Now().UTC())
		// The same daily pass keeps the stored answers packed and within their limit.
		packed, dropped, serr := newStorage(s, lib).Enforce(ctx)
		r.SetResult(map[string]any{"removed": n, "packed": packed, "dropped": dropped})
		return errors.Join(err, serr)
	})
	cleanup := newCleanup(s, q, lib) // clean-up rules: their daily run
	// Old search results: once a day, Releases nothing needs.
	q.Handle(sources.KindCleanReleases, func(ctx context.Context, r *jobs.Run) error {
		n, err := sources.PruneReleases(ctx, s, time.Now().UTC())
		r.SetResult(map[string]any{"removed": n})
		return err
	})
	q.ProbeSchedule(health.KindCheck, he.Probe)
	// Connected Jackett: its Sources follow its sites; no bridge, no run.
	bridges := &sources.BridgeService{Store: s, Vault: vault}
	q.Handle(sources.BridgeKindCheck, bridges.HandleCheck)
	q.ProbeSchedule(sources.BridgeKindCheck, bridges.Probe)
	// Plex watchlists (Requests): registered here with the other kinds; the
	// reader is set once Requests and sign-in are up, and a pass before
	// that finds nothing to do.
	var watchlists atomic.Pointer[requests.Watchlists]
	q.Handle(requests.KindPlexWatchlists, func(ctx context.Context, r *jobs.Run) error {
		if w := watchlists.Load(); w != nil {
			return w.Run(ctx, r)
		}
		r.SetResult(map[string]any{"skipped": "starting"})
		return nil
	})
	q.ProbeSchedule(requests.KindPlexWatchlists, func(ctx context.Context, now time.Time) (bool, any, error) {
		if w := watchlists.Load(); w != nil {
			return w.Probe(ctx, now)
		}
		return false, nil, nil
	})
	// Subtitles: searches after imports and better copies, two schedules.
	subs := &subtitles.Service{Store: s, Live: hub, Vault: vault}
	subs.Register(q)
	if !c.SafeMode {
		s.OnEvent(func(e domain.Event) {
			if pc.On(parts.Subtitles) {
				subs.OnEvent(e)
			}
		})
	}
	im.OnLowSpace = he.LowSpace
	// Slots a crash left searching go back to looking before any Job runs
	// (in safe mode nothing searches; the next normal start does it).
	if !c.SafeMode {
		if n, err := sr.SweepSearching(ctx, 30*time.Minute); err != nil || n > 0 {
			log.Printf("slots left searching: %d put back, error %v", n, err)
		}
	}
	if o.kinds != nil {
		o.kinds(q.Kinds())
	}
	var pluginEvents atomic.Pointer[plugins.Engine] // set once the plugins start below; their sites are wired before any Job runs
	wireSourcePlugins(phooks.Broker, pluginEvents.Load, s.Read())
	wireImportCheck(im, phooks.Broker, pluginEvents.Load, he)
	wireReleasePolicy(sr, phooks, pluginEvents.Load, optional)
	if err := q.Start(ctx); err != nil {
		return err
	}
	defer q.Stop()
	for p, label := range map[jobs.Pool]string{jobs.PoolCore: "Core workers", jobs.PoolIO: "Search and download workers", jobs.PoolHeavy: "Import and scan workers", jobs.PoolMigrate: "Import from other apps worker", jobs.PoolTranslate: "Subtitle translation worker", jobs.PoolMake: "Subtitle plugin worker", jobs.PoolRescan: "Library rescan worker"} {
		if pools[p] == 0 {
			reg.Set(jobs.StageKey("jobs_"+string(p)), "stage", label, jobs.Off, notStarted)
			continue
		}
		reg.Set(jobs.StageKey("jobs_"+string(p)), "stage", label, jobs.Running, "")
	}
	optional(jobs.Loop{Name: "downloads", Label: "Download sync", Run: func(ctx context.Context) error {
		// The reader lives and dies with this loop: it stops after dm.Run
		// returns (or panics), then flushes with its own deadline.
		dls.Around(ctx, dm.Run)
		return nil
	}})
	optional(jobs.Loop{Name: "schedules", Label: "Schedules", Every: time.Minute, Run: func(ctx context.Context) error {
		_, err := q.RunSchedules(ctx, time.Now().UTC())
		return err
	}})
	// Right after start, a Source that cannot be reached is tried again once its 1-minute wait is over (looked at every 15 seconds).
	optional(jobs.Loop{Name: "startup_retry", Label: "Source retries after start", Every: 15 * time.Second, Run: sr.RetryStartup})
	optional(jobs.Loop{Name: "stranded_imports", Label: "Stranded imports", Every: 10 * time.Minute, Run: func(ctx context.Context) error {
		n, err := im.RequeueStranded(ctx, func(ctx context.Context, id int64) {
			enqueue(ctx, importer.KindImport, domain.Subject{Type: "download", ID: id}, nil, fmt.Sprintf("import:%d", id))
		})
		if n > 0 {
			log.Printf("stranded show downloads: queued %d imports again", n)
		}
		return err
	}})
	optional(jobs.Loop{Name: "watch_folders", Label: "Watched folders", Every: importer.WatchEvery, Deadline: time.Hour, Run: im.WatchPass})
	optional(jobs.Loop{Name: "gates", Label: "Release gates", Every: time.Minute, Run: lib.GatesPass})
	optional(jobs.Loop{Name: "omdb_scores", Label: "IMDb, Rotten Tomatoes and Metacritic scores", Every: library.OMDbEvery, Run: lib.OMDbPass})
	optional(jobs.Loop{Name: "trakt_ratings", Label: "Trakt ratings", Every: library.TraktEvery, Run: lib.TraktPass})
	au, err := startAuth(ctx, s, vault, c, unmapped != "")
	if err != nil {
		return authRefused(err, hold)
	}
	defer au.Close()
	loop(jobs.Loop{Name: "sessions", Label: "Session clean-up", Every: time.Hour, Run: au.Cleanup})
	var restarting atomic.Bool
	restart := func() {
		time.Sleep(500 * time.Millisecond) // let the answer reach the page
		restarting.Store(true)
		stop()
	}
	// exitApp is the controls' whole-app restart, restart in safe mode and
	// shut down: the server stops cleanly and main exits, so Docker's
	// restart policy starts the app again (unless the policy is "no").
	var exitCode atomic.Int32
	exitCode.Store(-1)
	exitApp := func(how string) error {
		code := int32(exitRestart)
		switch how {
		case "safe_mode":
			if err := os.WriteFile(filepath.Join(c.ConfigDir, safeNextFile), []byte("restart in safe mode asked for from the controls\n"), 0o600); err != nil {
				log.Printf("holyarrs: could not mark the next start as safe mode, so nothing restarts: %v", err)
				return err
			}
		case "shutdown":
			code = 0
		}
		go func() {
			time.Sleep(500 * time.Millisecond) // let the answer reach the page
			exitCode.Store(code)
			stop()
		}()
		return nil
	}
	sender := &alerts.Sender{Store: s, Vault: vault, Lang: func(ctx context.Context) string { return accounts.OwnerLanguage(ctx, s.Read()) },
		Pictures: hosted.Service.Base() + "/v1/img"}
	sender.Tap = func(m alerts.Message) { tellPlugins(pluginEvents.Load(), m) }
	sender.Watch(ctx)
	go sender.RunSummary(ctx)
	sender.WatchPlugins(ctx, func(ev string, id int64, p alerts.Payload) {
		if pe := pluginEvents.Load(); pe != nil {
			pe.DeliverEvent(ev, id, p)
		}
	})
	media := &mediaservers.Linker{Store: s, Vault: vault, Paused: c.SafeMode, Asked: requests.AskedForLabels(s), Favs: requests.FavouriteList(s), PluginServer: pluginMediaServer(phooks),
		Langs: mediaservers.TrackLanguages{Norm: subtitles.NormLanguage, Match: subtitles.LangMatches, Three: subtitles.ThreeLetter}, Trakt: ol.TraktAuth, Simkl: ol.SimklAuth}
	reg.AlsoWait(func() { media.Stop(); media.Wait() })
	au.SetMediaLinks(accounts.MediaLinks{Servers: media.LinkServers, Accounts: media.ServerAccounts, Linked: media.ReadWatchHistorySoon,
		Forget: func(ctx context.Context, kind string) error { return mediaservers.RemoveKind(ctx, s, vault, kind) }, Libraries: media.AccountLibraries, Make: media.MakeAccount, Unmake: media.RemoveAccount})
	reg.AlsoWait(he.Wait)
	if !c.SafeMode {
		media.Watch(ctx)
		lib.WatchIDFiles()
	}
	optional(jobs.Loop{Name: "pack_watched", Label: "Season packs watched check", Every: 15 * time.Minute, Run: func(ctx context.Context) error {
		ids, err := downloads.PackTitles(ctx, s.Read())
		if err != nil {
			return err
		}
		return media.AdvancePacks(ctx, ids, dm.Advance)
	}})
	optional(jobs.Loop{Name: "watch_history", Label: "Watch history read", Every: 30 * time.Minute, Run: media.CheckPeopleAndHistory})      // removed people; history only while it is on
	optional(jobs.Loop{Name: "owned_titles", Label: "Owned titles read", Every: 30 * time.Minute, Run: media.ReadOwned})                    // only libraries counted as owned
	optional(jobs.Loop{Name: "plex_labels", Label: "Plex labels", Every: 15 * time.Minute, Run: media.LabelPass})                           // only while the owner keeps it on
	optional(jobs.Loop{Name: "default_tracks", Label: "Default tracks", Every: 15 * time.Minute, Run: media.TracksPass})                    // only while the owner keeps it on
	optional(jobs.Loop{Name: "media_favourites", Label: "Jellyfin and Emby favourites", Every: 15 * time.Minute, Run: media.FavouritePass}) // only while the owner keeps it on
	defer sender.Wait()
	requestsSvc := &requests.Service{Store: s, Library: lib, Metadata: md, Alerts: sender, Live: hub, AnimeMap: hosted.Service.AnimeMap, Unfavourite: media.Unfavourite}
	readyCheck.Store(requestsSvc)
	optional(jobs.Loop{Name: "wishlist", Label: "Requests ready check", Every: 30 * time.Second, Run: func(ctx context.Context) error {
		requestsSvc.FillAskDetailsLater() // imported asks' names, until found
		_, err := requestsSvc.CheckReady(ctx)
		return err
	}})
	// Follows go with the title's part, so their notices run on their own and
	// keep going while the Requests are off. A followed movie may also be told
	// by the ready check above; each follower still hears it once.
	optional(jobs.Loop{Name: "follow_notices", Label: "Follow notices", Every: 30 * time.Second, Run: func(ctx context.Context) error {
		if _, err := requestsSvc.TellMovieFollows(ctx); err != nil {
			return err
		}
		if _, err := requestsSvc.SendEpisodeNotices(ctx); err != nil {
			return err
		}
		_, err := requestsSvc.SendAlbumNotices(ctx)
		return err
	}})
	requestsSvc.PrefetchParts = true
	// Plex watchlists are read with each person's own kept Plex sign-in;
	// imported Plex friends' with the owner's Plex link.
	plexWatch := &requests.Watchlists{Asks: requestsSvc, Base: env("HOLYARRS_PLEX_DISCOVER_URL", requests.DefaultPlexDiscover),
		Token: au.PlexToken, ClientID: au.PlexClientID, Owner: au.PlexOwnerLink,
		PlexTV: env(accounts.EnvPlexURL, requests.DefaultPlexTV), Community: env("HOLYARRS_PLEX_COMMUNITY_URL", requests.DefaultPlexCommunity)}
	watchlists.Store(plexWatch)
	requestsSvc.WatchAdd = plexWatch.Push
	go requestsSvc.BackfillParts(context.Background())
	requestsSvc.WatchEpisodes()
	requestsSvc.WatchTMDBFollows()
	reg.Set(jobs.StageKey("alerts"), "stage", "Alerts", jobs.Running, "")
	if c.SafeMode {
		reg.Set(jobs.StageKey("media_servers"), "stage", "Media-server refresh", jobs.Off, notStarted)
	} else {
		reg.Set(jobs.StageKey("media_servers"), "stage", "Media-server refresh", jobs.Running, "")
	}
	reg.Set(jobs.StageKey("events"), "stage", "Event hooks", jobs.Running, "")
	defer requestsSvc.Wait()
	// Artist packages are copied to disk on a schedule (no credential sent);
	// the hosted music source answers from them first.
	pkgs, own := &music.PackageSync{Store: s, Source: hosted.Service}, ownExtras(hosted)
	hosted.Service.SetLocalMusic(pkgs)
	// Plugins stop before run returns, so none outlives HolyArrs (also in safe mode, where one can still be started by hand).
	pe := startPlugins(ctx, c, key, version, phooks, sender)
	pluginEvents.Store(pe)
	defer pe.StopAll()
	go cardUpdates(c).Run(ctx)
	au.SetPluginThemes(pe.Themes)
	packs := newThemePacks(c, pe, au)
	langs := newLanguages(c, pe, func() bool { return accounts.HasOwner(ctx, s.Read()) })
	a := buildHandlers(services{Plugins: pe, PluginHooks: phooks, Languages: langs, ThemePacks: packs, Bridges: bridges, Packages: pkgs, Library: lib, Lists: ol, Store: s, Queue: q, Live: hub, Metadata: md, Version: version, Auth: au, Backups: bm, Restart: restart,
		Secrets: vault, TraktBase: os.Getenv("HOLYARRS_TRAKT_URL"), MetadataUp: metadataUp(hosted), MetadataOwnTMDB: func(ctx context.Context) bool { return hosted.OwnKey || hosted.Fallback.Ready(ctx) }, MetadataModes: hosted.Modes, OwnAddresses: hosted.OwnAddresses, MetadataTest: hosted.TestKey, MetadataEnvKey: hosted.OwnKey, ServiceTop: hosted.Service.ServiceTop, TrailerPick: func(ctx context.Context, kind, id, lang string) (string, error) {
			t, err := hosted.Service.TrailerPick(ctx, kind, id, lang)
			return t.Key, err
		}, AnimeMap: hosted.Service.AnimeMap, ExtraArt: metadata.ModeArt(hosted.Modes, hosted.Service.Art, own.Art), ImageBase: hosted.Service.Base() + "/v1/img", MusicControl: hosted.Service.Control, ArtistVideos: hosted.Service.ArtistVideos, PluginDetails: phooks.PluginDetails, ExtraRatings: phooks.WithPluginRatings(metadata.ModeRatings(hosted.Modes, hosted.Service.Ratings, own.Ratings)), CountryCount: hosted.Gate.SetCountryCount, WikiTitle: hosted.Service.WikiTitle, WikiPerson: hosted.Service.WikiPerson, AwardWinners: hosted.Service.AwardWinners, Alerts: sender, Asks: requestsSvc, Watchlists: plexWatch, Search: sr, Downloads: dm, DLSync: dls, Health: he, Updates: uc, Media: media, Cleanup: cleanup, Subtitles: subs, States: reg, SafeMode: c.SafeMode, Parts: pc, ExitApp: exitApp, Mover: mover,
		Log: applogs, ConfigDir: c.ConfigDir, SavePath: c.SavePath, URLBase: c.URLBase, Deps: musicSources})
	// "Count this install" rides on every request to the metadata server.
	a.ApplyCountryCount(ctx)
	// The arr API's webhook records hear of every import, as Alerts do.
	arrHooks := a.arr()
	arrHooks.Watch(ctx)
	defer arrHooks.Wait()
	// Matching in the reader's queue is link-only: it never adds a title.
	dls.Match = a.DownloadsWeb().MatchLinkOnly
	// Push updates of the snapshots to the Downloads page (only while on).
	dls.Pub = &downloads.SnapshotPublisher{Store: dls.Store, Build: a.DownloadsWeb().PublishDL, Health: a.DownloadsWeb().PublishDLHealth}
	if !c.SafeMode {
		a.StartExplore(ctx)
	}
	for _, l := range a.MusicLoops() {
		optional(l)
	}
	for _, l := range a.Trailers().Loops() {
		optional(l)
	}
	startTrailers(a.Trailers(), he)
	// Health starts once every check is wired (the trailers check comes
	// from the API), so its first run sees them all.
	reg.Set(jobs.StageKey("health"), "stage", "Health checks", jobs.Running, "")
	reg.GoGuard("health", func() {
		if _, err := he.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("health: %v", err)
		}
	})
	pc.Start(ctx)
	// The first start of a new version brings the language packs up to date
	// before the app opens, so people keep seeing their language.
	keepLanguages(ctx, langs, func() []string { return accounts.AccountLanguages(ctx, s.Read()) })
	swap.set(routes(a, c))
	logs.Alwaysf("holyarrs %s: config %s, listening on %s%s", version, c.ConfigDir, ln.Addr(), c.URLBase)
	if o.ready != nil {
		o.ready(reg, ln.Addr().String())
	}
	markReady(ctx, ln.Addr().String()+c.URLBase)
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return stopReason(&restarting, switching, &exitCode)
}

func main() {
	plugins.RunSandboxHelper()
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		os.Exit(healthcheckCmd())
	}
	if len(os.Args) > 1 && (os.Args[1] == "help" || os.Args[1] == "--help" || os.Args[1] == "-h") {
		printHelp(os.Stdout)
		return
	}
	// FILE__, UMASK and PUID/PGID come first, for the server and for every
	// command that opens the database, so a root docker exec never leaves
	// root-owned files. Started as root on Linux this restarts as PUID:PGID.
	if err := startup.StartRunAs(configDirArg(os.Args[1:])); err != nil {
		log.Printf("holyarrs: %v", err)
		os.Exit(1)
	}
	// After FILE__ so FILE__HOLYARRS__AUTH__APIKEY works too.
	applyArrNames()
	if code, ok := subcommand(os.Args[1:]); ok {
		os.Exit(code)
	}
	c, err := parseFlags(os.Args[1:], os.Stderr)
	if err != nil {
		os.Exit(2)
	}
	launchUpdate(c)
	var ex errAppExit
	if err := run(c); errors.Is(err, errRestart) {
		log.Printf("holyarrs: stopping so the restore is put in place on the next start")
		os.Exit(exitRestart)
	} else if errors.Is(err, errSwitch) {
		switchVersion()
	} else if errors.As(err, &ex) {
		log.Printf("holyarrs: stopped as asked for from the controls (exit %d)", ex.code)
		os.Exit(ex.code)
	} else if err != nil {
		log.Fatalf("holyarrs: %v", err)
	}
}
