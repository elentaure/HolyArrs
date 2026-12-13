package mediaservers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/webserver"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// putWatched marks a movie or one episode watched or not; the next
// scheduled watch history run writes it to the media servers that can hold it.
func (h *Handlers) putWatched(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		webserver.Fail(w, http.StatusBadRequest, "bad title id")
		return
	}
	var in struct {
		Watched    *bool  `json:"watched"`
		Season     int    `json:"season"`
		Episode    int    `json:"episode"`
		LastPlayed string `json:"last_played"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in) != nil || in.Watched == nil {
		webserver.Fail(w, http.StatusBadRequest, `send {"watched": true} or {"watched": false}, with "season" and "episode" for a show`)
		return
	}
	at := time.Now().UTC()
	if in.LastPlayed != "" {
		if at, err = time.Parse(time.RFC3339, in.LastPlayed); err != nil || at.After(time.Now().Add(5*time.Minute)) {
			webserver.Fail(w, http.StatusBadRequest, "last_played must be an RFC 3339 time, not in the future")
			return
		}
	}
	var t mediafiles.Title
	if err := mediafiles.LoadTitle(r.Context(), h.Store.Read(), id, &t); errors.Is(err, database.ErrNotFound) {
		webserver.Fail(w, http.StatusNotFound, "no such title")
		return
	} else if err != nil {
		internalError(w, err)
		return
	}
	movie := t.Kind == "movie" && in.Season == 0 && in.Episode == 0
	episode := t.Kind == "show" && in.Season >= 0 && in.Episode > 0
	if !movie && !episode {
		webserver.Fail(w, http.StatusBadRequest, `mark a movie, or one episode of a show by "season" and "episode"`)
		return
	}
	mark := localWatch{title: id, season: in.Season, episode: in.Episode, watched: *in.Watched, at: at}
	if err := setLocalWatched(r.Context(), h.Store, actorOf(r), mark); err != nil {
		internalError(w, err)
		return
	}
	webserver.WriteJSON(w, http.StatusOK, map[string]bool{"saved": true})
}
