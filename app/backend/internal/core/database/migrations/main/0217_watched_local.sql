-- Watched marks the owner set in HolyArrs, one per movie or episode, and when
-- each was written to the media servers (NULL: still waiting).
CREATE TABLE watched_local (
    title_id        INTEGER NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    season          INTEGER NOT NULL DEFAULT 0,
    episode         INTEGER NOT NULL DEFAULT 0,
    watched         INTEGER NOT NULL CHECK (watched IN (0, 1)),
    last_watched_at TEXT NOT NULL,
    pushed_at       TEXT,
    updated_at      TEXT NOT NULL,
    updated_by      TEXT NOT NULL,
    PRIMARY KEY (title_id, season, episode)
);
