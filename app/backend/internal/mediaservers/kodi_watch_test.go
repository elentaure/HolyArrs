package mediaservers

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/accounts"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// kodiAnswers is a Kodi library: one movie matched by id, one unplayed, one
// show with one played episode.
func kodiAnswers() map[string]string {
	at := time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC).In(time.Local).Format(kodiTimeLayout)
	return map[string]string{
		"Profiles.GetCurrentProfile": `{"id":1,"jsonrpc":"2.0","result":{"label":"Living room"}}`,
		"VideoLibrary.GetMovies": `{"id":1,"jsonrpc":"2.0","result":{"movies":[
			{"movieid":1,"playcount":2,"lastplayed":"` + at + `","uniqueid":{"tmdb":"65"}},
			{"movieid":2,"playcount":0,"lastplayed":"","uniqueid":{"tmdb":"66"}}
		],"limits":{"start":0,"end":2,"total":2}}}`,
		"VideoLibrary.GetTVShows": `{"id":1,"jsonrpc":"2.0","result":{"tvshows":[{"tvshowid":60,"uniqueid":{"tvdb":"70900"}}],"limits":{"total":1}}}`,
		"VideoLibrary.GetEpisodes": `{"id":1,"jsonrpc":"2.0","result":{"episodes":[
			{"episodeid":7,"tvshowid":60,"season":1,"episode":2,"playcount":1,"lastplayed":"` + at + `"}
		],"limits":{"total":1}}}`,
		"VideoLibrary.SetMovieDetails":   `{"id":1,"jsonrpc":"2.0","result":"OK"}`,
		"VideoLibrary.SetEpisodeDetails": `{"id":1,"jsonrpc":"2.0","result":"OK"}`,
	}
}

func kodiWorld(t *testing.T, answers map[string]string) (*world, *Linker, domain.MediaServer, func() []kodiCall, map[string]int64) {
	t.Helper()
	w := newWorld(t)
	srv, calls := fakeKodi(t, "pw", answers)
	m, err := Add(context.Background(), w.s, w.v, Input{Name: "Kodi", Kind: "kodi", URL: srv.URL, Username: "kodi", Token: "pw"}, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]int64{}
	for i, src := range []struct{ kind, key string }{{"movie", "tmdb:65"}, {"movie", "tmdb:66"}, {"show", "tvdb:70900"}} {
		source, value, _ := strings.Cut(src.key, ":")
		ti := &mediafiles.Title{Kind: src.kind, Name: "T" + strconv.Itoa(i), SortName: "t", MetadataSource: "local", Status: "released",
			SourceIDs: map[string]string{source: value}, GateDriver: "none", NewPartsPolicy: "all", ReleaseGate: "released",
			WhyAdded: "by_hand", State: "active", Aliases: []string{}, MusicTypes: []string{}, Artwork: []string{}}
		if err := w.s.Write(context.Background(), func(tx *sql.Tx) error {
			_, err := database.Insert(tx, "titles", ti, domain.System)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		id := ti.ID
		keys[src.kind+"|"+src.key] = id
	}
	return w, &Linker{Store: w.s, Vault: w.v}, m, calls, keys
}

func TestKodiWatchPass(t *testing.T) {
	_, l, m, _, keys := kodiWorld(t, kodiAnswers())
	p, err := l.kodiWatchPass(context.Background(), m, keys)
	if err != nil {
		t.Fatal(err)
	}
	rows := p.list()
	slices.SortFunc(rows, func(a, b watchRow) int { return int(a.title - b.title) })
	if len(rows) != 2 {
		t.Fatalf("rows: %+v", rows)
	}
	if r := rows[0]; r.title != keys["movie|tmdb:65"] || r.plays != 2 || r.name != "Living room" ||
		r.last == nil || !r.last.Equal(time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)) {
		t.Errorf("movie: %+v", r)
	}
	if r := rows[1]; r.title != keys["show|tvdb:70900"] || r.season != 1 || r.episode != 2 || r.kind != "episode" {
		t.Errorf("episode: %+v", r)
	}
}

func TestKodiPagesStopAtEmptyList(t *testing.T) {
	_, l, m, _, _ := kodiWorld(t, map[string]string{"VideoLibrary.GetMovies": `{"id":1,"jsonrpc":"2.0","result":{"limits":{"start":0,"end":0,"total":0}}}`})
	if err := l.kodiPages(context.Background(), m, "VideoLibrary.GetMovies", "movies", map[string]any{}, func(kodiItem) { t.Error("item") }); err != nil {
		t.Fatal(err)
	}
}

func sets(calls []kodiCall) []kodiCall {
	var out []kodiCall
	for _, c := range calls {
		if c.Method == "VideoLibrary.SetMovieDetails" || c.Method == "VideoLibrary.SetEpisodeDetails" {
			out = append(out, c)
		}
	}
	return out
}

func TestPushWatched(t *testing.T) {
	ctx := context.Background()
	w, l, _, calls, keys := kodiWorld(t, kodiAnswers())
	movie, unplayed, show := keys["movie|tmdb:65"], keys["movie|tmdb:66"], keys["show|tvdb:70900"]
	mark := func(title int64, season, episode int, watched bool, at time.Time) {
		t.Helper()
		if err := setLocalWatched(ctx, w.s, domain.System, localWatch{title: title, season: season, episode: episode, watched: watched, at: at}); err != nil {
			t.Fatal(err)
		}
	}
	// Older than Kodi's play: Kodi wins. Never played: written. Newer
	// unwatched: written.
	mark(movie, 0, 0, true, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	mark(unplayed, 0, 0, true, time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC))
	mark(show, 1, 2, false, time.Now())
	if err := l.PushWatched(ctx); err != nil {
		t.Fatal(err)
	}
	got := sets(calls())
	if len(got) != 2 {
		t.Fatalf("writes: %+v", got)
	}
	for _, c := range got {
		switch c.Method {
		case "VideoLibrary.SetMovieDetails":
			want := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC).In(time.Local).Format(kodiTimeLayout)
			if c.Params["movieid"] != 2.0 || c.Params["playcount"] != 1.0 || c.Params["lastplayed"] != want {
				t.Errorf("movie: %+v", c.Params)
			}
		default:
			if c.Params["episodeid"] != 7.0 || c.Params["playcount"] != 0.0 {
				t.Errorf("episode: %+v", c.Params)
			}
		}
	}
	// Everything was sent: nothing is read or written again.
	n := len(calls())
	if err := l.PushWatched(ctx); err != nil || len(calls()) != n {
		t.Fatalf("second push: %v, %d new calls", err, len(calls())-n)
	}
}

// A mark stays waiting while Kodi cannot take it.
func TestPushWatchedRetries(t *testing.T) {
	ctx := context.Background()
	answers := kodiAnswers()
	delete(answers, "VideoLibrary.SetMovieDetails")
	w, l, _, _, keys := kodiWorld(t, answers)
	if err := setLocalWatched(ctx, w.s, domain.System, localWatch{title: keys["movie|tmdb:66"], watched: true, at: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := l.PushWatched(ctx); err == nil {
		t.Fatal("no error")
	}
	marks, err := localWatches(ctx, w.s.Read())
	if err != nil || len(marks) != 1 || marks[0].pushed {
		t.Fatalf("marks: %+v %v", marks, err)
	}
}

// The owner sees what Kodi played and what was marked here; an "unwatched"
// mark hides a play until the server sees a newer one.
func TestOwnerMarks(t *testing.T) {
	ctx := context.Background()
	w, l, m, _, keys := kodiWorld(t, kodiAnswers())
	movie, other, show := keys["movie|tmdb:65"], keys["movie|tmdb:66"], keys["show|tvdb:70900"]
	if err := w.s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO users(created_at, created_by, updated_at, updated_by, name, role, password_hash)
			SELECT '2026-01-01T00:00:00.000000000Z', '{}', '2026-01-01T00:00:00.000000000Z', '{}', 'o', 'owner', ''
			WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'owner')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	owner := accounts.OwnerID(ctx, w.s.Read())
	if err := SetWatchHistory(ctx, w.s, true, domain.System); err != nil {
		t.Fatal(err)
	}
	p, err := l.kodiWatchPass(ctx, m, keys)
	if err != nil {
		t.Fatal(err)
	}
	if err := replaceWatchState(ctx, w.s, m.ID, p.list(), time.Now()); err != nil {
		t.Fatal(err)
	}
	mine := func() MyWatched {
		t.Helper()
		out, err := WatchedBy(ctx, w.s.Read(), owner)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := mine(); !got.Linked || !slices.Equal(got.Movies, []int64{movie}) || got.Shows[show][1] != 1 {
		t.Fatalf("from Kodi: %+v", got)
	}
	for _, mk := range []localWatch{{title: other, watched: true, at: time.Now()}, {title: show, season: 1, episode: 2, at: time.Now()},
		{title: movie, at: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}} {
		if err := setLocalWatched(ctx, w.s, domain.System, mk); err != nil {
			t.Fatal(err)
		}
	}
	// The movie was played after its "unwatched" mark, so the play stands.
	if got := mine(); !slices.Equal(got.Movies, []int64{movie, other}) || len(got.Shows) != 0 {
		t.Fatalf("with marks: %+v", got)
	}
}

func TestPutWatched(t *testing.T) {
	w, l, _, _, keys := kodiWorld(t, kodiAnswers())
	h := &Handlers{Store: w.s, Linker: l}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v1/titles/{id}/watched", h.putWatched)
	movie, show := strconv.FormatInt(keys["movie|tmdb:65"], 10), strconv.FormatInt(keys["show|tvdb:70900"], 10)
	for _, c := range []struct {
		id, body string
		want     int
	}{
		{movie, `{"watched":true}`, 200},
		{movie, `{}`, 400},
		{movie, `{"watched":true,"episode":1}`, 400},
		{show, `{"watched":true}`, 400},
		{show, `{"watched":false,"season":0,"episode":3,"last_played":"2026-01-02T03:04:05Z"}`, 200},
		{movie, `{"watched":true,"last_played":"2999-01-01T00:00:00Z"}`, 400},
		{"999999", `{"watched":true}`, 404},
	} {
		r := httptest.NewRecorder()
		mux.ServeHTTP(r, httptest.NewRequest("PUT", "/api/v1/titles/"+c.id+"/watched", strings.NewReader(c.body)))
		if r.Code != c.want {
			t.Errorf("%s %s: %d %s", c.id, c.body, r.Code, r.Body)
		}
	}
	marks, err := localWatches(context.Background(), w.s.Read())
	if err != nil || len(marks) != 2 {
		t.Fatalf("marks: %+v %v", marks, err)
	}
}

func TestKodiAdvanceReadsPlayedEpisodes(t *testing.T) {
	_, l, m, _, _ := kodiWorld(t, kodiAnswers())
	got, err := l.watchedEpisodes(context.Background(), &watchedOn{m: m}, []string{"tvdb:70900"})
	if err != nil || !slices.Equal(got, [][2]int{{1, 2}}) {
		t.Fatalf("%v %v", got, err)
	}
}

// A movie Kodi has no known id for is matched by its file, through the
// server's path map.
func TestKodiMatchesByPath(t *testing.T) {
	ctx := context.Background()
	answers := kodiAnswers()
	answers["VideoLibrary.GetMovies"] = `{"id":1,"jsonrpc":"2.0","result":{"movies":[
		{"movieid":9,"playcount":1,"lastplayed":"2026-12-01 20:00:00","uniqueid":{},"file":"smb://nas/media/Film (2020)/Film.mkv"}
	],"limits":{"total":1}}}`
	w, l, m, _, keys := kodiWorld(t, answers)
	title := keys["movie|tmdb:65"]
	root := filepath.Join(w.lib, "x")
	m.PathFrom, m.PathTo = root, "smb://nas/media"
	if err := w.s.Write(ctx, func(tx *sql.Tx) error {
		lf := &mediafiles.LibraryFolder{Path: root, Kind: "movie", Label: "M", Health: "ok", SameDiskAs: []int64{}, NewTitleTags: []string{}, NewTitleAudio: []string{}}
		if _, err := database.Insert(tx, "library_folders", lf, domain.System); err != nil {
			return err
		}
		var rules int64
		if err := tx.QueryRow("SELECT id FROM pick_rules LIMIT 1").Scan(&rules); err != nil {
			return err
		}
		v := &mediafiles.Version{TitleID: title, Label: "Main", PickRulesID: rules, LibraryFolderID: lf.ID, FolderName: "Film (2020)", IsMain: true, AudioLanguages: []string{}}
		if _, err := database.Insert(tx, "versions", v, domain.System); err != nil {
			return err
		}
		f := &mediafiles.File{VersionID: v.ID, RelativePath: "Film (2020)/Film.mkv", Size: 1, AddedAt: time.Now(), Role: "main", State: "present",
			Origin: "adopted", PlacedBy: "none", SlotIDs: []int64{}, Languages: []string{}, MediaInfo: map[string]any{}}
		_, err := database.Insert(tx, "files", f, domain.System)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	p, err := l.kodiWatchPass(ctx, m, keys)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(p.list(), func(r watchRow) bool { return r.title == title && r.kind == "movie" }) {
		t.Fatalf("rows: %+v", p.list())
	}
}
