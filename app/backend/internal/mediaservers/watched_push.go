package mediaservers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// Marks the owner set in HolyArrs are written to the media servers that can
// hold watched state: Kodi. What a server reports is never turned into a mark,
// so nothing loops back.

// PushWatched writes the marks not yet sent. A mark stays waiting until every
// Kodi server was read and at least one that has the title holds it.
func (l *Linker) PushWatched(ctx context.Context) error {
	all, err := localWatches(ctx, l.Store.Read())
	if err != nil {
		return err
	}
	var marks []localWatch
	for _, w := range all {
		if !w.pushed {
			marks = append(marks, w)
		}
	}
	if len(marks) == 0 {
		return nil
	}
	ms, err := enabledServers(ctx, l.Store.Read())
	if err != nil {
		return err
	}
	keys, err := mediafiles.TitlesBySourceID(ctx, l.Store.Read())
	if err != nil {
		return err
	}
	found, failed := make([]bool, len(marks)), make([]bool, len(marks))
	unread := false
	var errs []error
	for _, m := range ms {
		if m.Kind != "kodi" || m.TokenSecretID == nil {
			continue
		}
		items := map[seenKey][]kodiItem{}
		if err := l.kodiLibrary(ctx, m, keys, func(title int64, it kodiItem) {
			k := seenKey{title, it.Season, it.Episode}
			items[k] = append(items[k], it)
		}); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			unread = true
			log.Printf("media servers: %s: watched state: %v", m.Name, err)
			errs = append(errs, fmt.Errorf("%s: %w", m.Name, err))
			continue
		}
		for i, w := range marks {
			for _, it := range items[seenKey{w.title, w.season, w.episode}] {
				found[i] = true
				if err := l.kodiSetWatched(ctx, m, it, w); err != nil {
					failed[i] = true
					errs = append(errs, fmt.Errorf("%s: %w", m.Name, err))
				}
			}
		}
	}
	for i, w := range marks {
		if unread || failed[i] || !found[i] {
			continue
		}
		if err := markLocalPushed(ctx, l.Store, w); err != nil {
			return err
		}
	}
	return errors.Join(errs...)
}

// kodiSetWatched writes one mark to one Kodi item. A play Kodi saw after the
// mark's time wins, and a higher playcount is kept.
func (l *Linker) kodiSetWatched(ctx context.Context, m domain.MediaServer, it kodiItem, w localWatch) error {
	seen := kodiPlayedAt(it.LastPlayed)
	// Kodi keeps whole seconds.
	at := w.at.Truncate(time.Second)
	if seen != nil && seen.After(at) {
		return nil
	}
	params := map[string]any{"playcount": 0}
	if w.watched {
		if it.PlayCount > 0 && seen != nil && seen.Equal(at) {
			return nil
		}
		params["playcount"] = max(it.PlayCount, 1)
		params["lastplayed"] = at.In(time.Local).Format(kodiTimeLayout)
	} else if it.PlayCount == 0 {
		return nil
	}
	method := "VideoLibrary.SetMovieDetails"
	if w.episode > 0 {
		method, params["episodeid"] = "VideoLibrary.SetEpisodeDetails", it.EpisodeID
	} else {
		params["movieid"] = it.MovieID
	}
	_, err := l.kodiCall(ctx, m, method, params)
	return err
}
