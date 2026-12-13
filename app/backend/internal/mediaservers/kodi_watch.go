package mediaservers

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// Kodi keeps one playcount and lastplayed per movie or episode for the
// profile in use, not per person, so a Kodi server has one account.
const kodiAccount = "kodi"

// kodiTimeLayout is Kodi's date and time, in the local time of its box.
const kodiTimeLayout = "2006-01-02 15:04:05"

// kodiItem is one movie, show or episode in a Kodi library answer.
type kodiItem struct {
	MovieID    int64             `json:"movieid"`
	TVShowID   int64             `json:"tvshowid"`
	EpisodeID  int64             `json:"episodeid"`
	Season     int               `json:"season"`
	Episode    int               `json:"episode"`
	PlayCount  int               `json:"playcount"`
	LastPlayed string            `json:"lastplayed"`
	File       string            `json:"file"`
	UniqueID   map[string]string `json:"uniqueid"`
}

func kodiPlayedAt(value string) *time.Time {
	at, err := time.ParseInLocation(kodiTimeLayout, value, time.Local)
	if err != nil {
		return nil
	}
	at = at.UTC()
	return &at
}

// kodiPages reads one list of Kodi's library (field names it in the answer)
// a page at a time. Kodi leaves the list out when it is empty.
func (l *Linker) kodiPages(ctx context.Context, m domain.MediaServer, method, field string, params map[string]any, each func(kodiItem)) error {
	for start := 0; ; {
		params["limits"] = map[string]int{"start": start, "end": start + watchPage}
		b, err := l.kodiCall(ctx, m, method, params)
		if err != nil {
			return err
		}
		var lists map[string]json.RawMessage
		var items []kodiItem
		var limits struct {
			Total int `json:"total"`
		}
		if json.Unmarshal(b, &lists) != nil || json.Unmarshal(lists["limits"], &limits) != nil ||
			(lists[field] != nil && json.Unmarshal(lists[field], &items) != nil) {
			return errors.New("the server's answer was not a Kodi library list")
		}
		for _, it := range items {
			each(it)
		}
		start += len(items)
		if len(items) == 0 || start >= limits.Total {
			return nil
		}
	}
}

func kodiTitle(ids map[string]string, kind string, keys map[string]int64) int64 {
	for _, name := range []string{"tmdb", "tvdb", "imdb"} {
		if v := ids[name]; v != "" {
			if id := keys[kind+"|"+name+":"+v]; id != 0 {
				return id
			}
		}
	}
	return 0
}

// kodiPathKey compares two paths as Kodi's box would.
func kodiPathKey(p string) string {
	k := strings.ReplaceAll(p, `\`, "/")
	if winPath(p) {
		k = strings.ToLower(k)
	}
	return k
}

// kodiPaths maps every Library file, as this server names it through its path
// map, to its title (keyed by kind, then path): for Kodi items that carry no id
// the Library knows.
func (l *Linker) kodiPaths(ctx context.Context, m domain.MediaServer, keys map[string]int64) (map[string]int64, error) {
	ids := make([]int64, 0, len(keys))
	kinds := map[int64]string{}
	for key, id := range keys {
		ids = append(ids, id)
		kinds[id], _, _ = strings.Cut(key, "|")
	}
	slices.Sort(ids)
	versions, folders, files, err := mediafiles.MainFilesOf(ctx, l.Store.Read(), slices.Compact(ids))
	if err != nil {
		return nil, err
	}
	roots := map[int64]string{}
	for _, f := range folders {
		roots[f.ID] = f.Path
	}
	byVersion := map[int64]mediafiles.Version{}
	for _, v := range versions {
		byVersion[v.ID] = v
	}
	out := map[string]int64{}
	for _, f := range files {
		v := byVersion[f.VersionID]
		if root := roots[v.LibraryFolderID]; root != "" {
			path := kodiPathKey(MapPath(m, filepath.Join(root, filepath.FromSlash(f.RelativePath))))
			out[kinds[v.TitleID]+"|"+path] = v.TitleID
		}
	}
	return out, nil
}

// kodiLibrary calls each with every movie and episode on the server that is a
// Library title; an episode's Season and Episode are Kodi's, a movie's are 0.
func (l *Linker) kodiLibrary(ctx context.Context, m domain.MediaServer, keys map[string]int64, each func(title int64, it kodiItem)) error {
	var paths map[string]int64
	var pathErr error
	byPath := func(kind, file string) int64 {
		if paths == nil && pathErr == nil {
			paths, pathErr = l.kodiPaths(ctx, m, keys)
		}
		return paths[kind+"|"+kodiPathKey(file)]
	}
	err := l.kodiPages(ctx, m, "VideoLibrary.GetMovies", "movies",
		map[string]any{"properties": []string{"playcount", "lastplayed", "uniqueid", "file"}},
		func(it kodiItem) {
			id := kodiTitle(it.UniqueID, "movie", keys)
			if id == 0 {
				id = byPath("movie", it.File)
			}
			if id != 0 {
				it.Season, it.Episode = 0, 0
				each(id, it)
			}
		})
	if err != nil {
		return err
	}
	shows := map[int64]int64{}
	err = l.kodiPages(ctx, m, "VideoLibrary.GetTVShows", "tvshows", map[string]any{"properties": []string{"uniqueid"}},
		func(it kodiItem) {
			if id := kodiTitle(it.UniqueID, "show", keys); id != 0 {
				shows[it.TVShowID] = id
			}
		})
	if err != nil {
		return err
	}
	err = l.kodiPages(ctx, m, "VideoLibrary.GetEpisodes", "episodes",
		map[string]any{"properties": []string{"tvshowid", "season", "episode", "playcount", "lastplayed", "file"}},
		func(it kodiItem) {
			id := shows[it.TVShowID]
			if id == 0 {
				id = byPath("show", it.File)
			}
			if id != 0 && it.Episode > 0 {
				each(id, it)
			}
		})
	return errors.Join(err, pathErr)
}

// kodiWatchPass reads what Kodi's current profile has played.
func (l *Linker) kodiWatchPass(ctx context.Context, m domain.MediaServer, keys map[string]int64) (*watchPass, error) {
	p := newWatchPass()
	p.names[kodiAccount] = m.Name
	if b, err := l.kodiCall(ctx, m, "Profiles.GetCurrentProfile", map[string]any{}); err == nil {
		var profile struct {
			Label string `json:"label"`
		}
		if json.Unmarshal(b, &profile) == nil && profile.Label != "" {
			p.names[kodiAccount] = profile.Label
		}
	}
	err := l.kodiLibrary(ctx, m, keys, func(title int64, it kodiItem) {
		if it.PlayCount > 0 {
			p.add(kodiAccount, title, it.Season, it.Episode, it.PlayCount, kodiPlayedAt(it.LastPlayed))
		}
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

// kodiShows maps the ids of every show on the server to its Kodi id.
func (l *Linker) kodiShows(ctx context.Context, m domain.MediaServer) (map[string]string, error) {
	out := map[string]string{}
	err := l.kodiPages(ctx, m, "VideoLibrary.GetTVShows", "tvshows", map[string]any{"properties": []string{"uniqueid"}},
		func(it kodiItem) {
			for name, v := range it.UniqueID {
				if v != "" {
					out[name+":"+v] = strconv.FormatInt(it.TVShowID, 10)
				}
			}
		})
	return out, err
}

// kodiWatchedEpisodes lists the show's episodes Kodi has played.
func (l *Linker) kodiWatchedEpisodes(ctx context.Context, m domain.MediaServer, show string) ([][2]int, error) {
	id, err := strconv.ParseInt(show, 10, 64)
	if err != nil {
		return nil, err
	}
	var out [][2]int
	err = l.kodiPages(ctx, m, "VideoLibrary.GetEpisodes", "episodes",
		map[string]any{"tvshowid": id, "properties": []string{"season", "episode", "playcount"}},
		func(it kodiItem) {
			if it.PlayCount > 0 {
				out = append(out, [2]int{it.Season, it.Episode})
			}
		})
	return out, err
}
