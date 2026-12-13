package database

import (
	"context"
	"database/sql"
	"reflect"
	"testing"
)

// 0188 rebuilds downloaders to allow the builtin adapter while keeping every
// column, saved row, dependent row, constraint and trigger intact.
func TestDownloadersKeptByBuiltinMigration(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	old, err := Open(dir, Options{MainMigrations: upTo(t, 187)})
	if err != nil {
		t.Fatal(err)
	}
	err = old.Write(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			`INSERT INTO downloaders(id,created_at,created_by,updated_at,updated_by,name,adapter,protocol,url,category,priority,after_import_per_type,category_after_import_movies,category_after_replace) VALUES(7,'a','{}','b','{}','Saved qB','qbittorrent','torrent','http://q','holyarrs',2,1,'movies-done','replaced')`,
			`INSERT INTO downloads(id,created_at,created_by,updated_at,updated_by,downloader_id,external_id,progress,state,started_by) VALUES(13,'a','{}','b','{}',7,'owned-external-id',0.4,'paused','{}')`,
			`INSERT INTO import_created(tbl,item_id,live) VALUES('downloaders',7,1)`,
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	cols := downloaderRows(t, old.Read(), "SELECT name, type, \"notnull\", dflt_value, pk FROM pragma_table_info('downloaders') ORDER BY cid")
	before := downloaderRows(t, old.Read(), "SELECT * FROM downloaders ORDER BY id")
	deps := downloaderRows(t, old.Read(), "SELECT * FROM downloads ORDER BY id")
	_ = old.Close()

	s, err := Open(dir, Options{MainMigrations: upTo(t, 188)})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := downloaderRows(t, s.Read(), "SELECT name, type, \"notnull\", dflt_value, pk FROM pragma_table_info('downloaders') ORDER BY cid"); !reflect.DeepEqual(got, cols) {
		t.Fatalf("columns changed: got %v want %v", got, cols)
	}
	if got := downloaderRows(t, s.Read(), "SELECT * FROM downloaders ORDER BY id"); !reflect.DeepEqual(got, before) {
		t.Fatal("saved Downloader row changed during rebuild")
	}
	if got := downloaderRows(t, s.Read(), "SELECT * FROM downloads ORDER BY id"); !reflect.DeepEqual(got, deps) {
		t.Fatal("dependent Download changed during rebuild")
	}
	if got := downloaderRows(t, s.Read(), "PRAGMA foreign_key_check"); len(got) != 0 {
		t.Fatalf("foreign key violations=%v", got)
	}
	err = s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO downloaders(created_at,created_by,updated_at,updated_by,name,adapter,protocol,url) VALUES('t','{}','t','{}','Built-in','builtin','torrent','/downloads')`)
		return err
	})
	if err != nil {
		t.Fatalf("builtin refused: %v", err)
	}
	if err := s.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO downloaders(created_at,created_by,updated_at,updated_by,name,adapter,protocol,url) VALUES('t','{}','t','{}','Odd','unsupported','torrent','http://x')`)
		return err
	}); err == nil {
		t.Fatal("adapter constraint lost")
	}
}
