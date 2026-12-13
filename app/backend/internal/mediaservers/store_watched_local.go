package mediaservers

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// localWatch is one mark the owner set in HolyArrs: a movie (season and
// episode 0) or an episode, watched or not, as of At.
type localWatch struct {
	title           int64
	season, episode int
	watched         bool
	at              time.Time
	pushed          bool
	updated         string // tells a mark set again during a push apart
}

// setLocalWatched saves a mark; setting it again sends it to the servers again.
func setLocalWatched(ctx context.Context, s *database.Store, by domain.Actor, w localWatch) error {
	who, err := json.Marshal(by)
	if err != nil {
		return err
	}
	return s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO watched_local(title_id, season, episode, watched, last_watched_at, pushed_at, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?, NULL, ?, ?)
			ON CONFLICT(title_id, season, episode) DO UPDATE SET watched = excluded.watched,
				last_watched_at = excluded.last_watched_at, pushed_at = NULL,
				updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
			w.title, w.season, w.episode, w.watched, database.FormatTime(w.at), database.FormatTime(time.Now()), string(who))
		return err
	})
}

// localWatches reads every mark.
func localWatches(ctx context.Context, q database.Lister) ([]localWatch, error) {
	rows, err := q.QueryContext(ctx, "SELECT title_id, season, episode, watched, last_watched_at, pushed_at IS NOT NULL, updated_at FROM watched_local")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []localWatch
	for rows.Next() {
		var w localWatch
		var at string
		if err := rows.Scan(&w.title, &w.season, &w.episode, &w.watched, &at, &w.pushed, &w.updated); err != nil {
			return nil, err
		}
		if w.at, err = time.Parse(database.TimeLayout, at); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func markLocalPushed(ctx context.Context, s *database.Store, w localWatch) error {
	return s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE watched_local SET pushed_at = ? WHERE title_id = ? AND season = ? AND episode = ? AND updated_at = ?",
			database.FormatTime(time.Now()), w.title, w.season, w.episode, w.updated)
		return err
	})
}

// playedSince says whether a media server saw a play of the mark's movie or
// episode after the mark's time.
func playedSince(ctx context.Context, q database.Querier, w localWatch) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT count(*) FROM watch_state WHERE title_id = ? AND season = ? AND episode = ? AND last_watched_at > ?",
		w.title, w.season, w.episode, database.FormatTime(w.at)).Scan(&n)
	return n > 0, err
}
