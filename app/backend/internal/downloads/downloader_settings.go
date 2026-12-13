package downloads

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/doctor"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/core/outbound"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/secrets"
	"github.com/HolyArrs/holyarrs/app/backend/internal/sources"
)

var (
	ErrName        = errors.New("give the Downloader a name of 1 to 80 characters")
	ErrNameUsed    = errors.New("another Downloader has that name")
	ErrAdapter     = errors.New("choose a supported Downloader kind")
	ErrURL         = errors.New("the address must start with http:// or https:// and name a host, with no name or password in it")
	ErrCategory    = errors.New("the category must be 1 to 64 characters with no slashes")
	ErrDelugeLabel = errors.New("Deluge labels use only lowercase letters, digits, _ - and .")
	ErrAria2Folder = errors.New("aria2 keeps each category in a folder, so the category must be a plain folder name")
	ErrPriority    = errors.New("priority must be 1 to 50 (1 is used first)")
	ErrPathMap     = errors.New("each path map needs both paths, each starting with /, a drive letter or \\\\server\\share")
	ErrUsername    = errors.New("the sign-in name must be at most 100 characters")
	ErrKeyNeed     = errors.New("SABnzbd needs its API key (SABnzbd: Config > General)")
	ErrQbitKey     = errors.New("switching qBittorrent between an API key and a user name needs the new key or password typed, so a password is never sent as a key")
	ErrQbitPass    = errors.New("a qBittorrent user name needs its password; leave both empty when qBittorrent lets HolyArrs in without signing in")
	ErrKeyAgain    = errors.New("the address changed to another host; type the key or password again so it is never sent to a new host by itself")
	ErrNoVault     = errors.New("keys cannot be stored: the secrets vault is not open")
	// ErrAfterImportCategory means a category after import was asked of a
	// Downloader other than qBittorrent.
	ErrAfterImportCategory = errors.New("moving a torrent to another category after import works with qBittorrent only")
	// ErrAfterImportSame means the category after import is one of the main categories.
	ErrAfterImportSame = errors.New("the category after import must differ from the Downloader's own categories")
	ErrBusy            = errors.New("this Downloader still has active downloads; pause it and let them finish first (its category and address cannot change, and it cannot be removed, while they run)")
)

// Input holds the fields a caller sets when saving a Downloader.
type Input struct {
	Name        string  `json:"name"`
	Adapter     string  `json:"kind"`
	URL         string  `json:"url"`
	Username    *string `json:"username"`
	Secret      string  `json:"secret"`
	ClearSecret bool    `json:"clear_secret"`
	Category    *string `json:"category"`
	// Category for one kind of title; "" uses Category.
	CategoryMovies *string          `json:"category_movies"`
	CategoryShows  *string          `json:"category_shows"`
	CategoryMusic  *string          `json:"category_music"`
	Priority       *int             `json:"priority"`
	PathMap        []domain.PathMap `json:"path_map"`
	AllowLocal     *bool            `json:"allow_local_network"`
	Writable       *bool            `json:"writable"`
	ClearFinished  *bool            `json:"clear_finished"`
	Tags           []string         `json:"tags"`
	// AfterSeeding: left out, the choice stays as it is.
	AfterSeeding *SeedingChoice `json:"after_seeding"`
	// CategoryAfterImport: "" clears it; qBittorrent only.
	CategoryAfterImport       *string `json:"category_after_import"`
	AfterImportPerType        *bool   `json:"after_import_per_type"`
	CategoryAfterImportMovies *string `json:"category_after_import_movies"`
	CategoryAfterImportShows  *string `json:"category_after_import_shows"`
	CategoryAfterImportMusic  *string `json:"category_after_import_music"`
	// CategoryAfterReplace: "" clears it; qBittorrent only.
	CategoryAfterReplace *string `json:"category_after_replace"`
	// OwnOnly: show and change only HolyArrs's own items.
	OwnOnly *bool `json:"own_only"`
	// Protocol is the download type of a "plugin" Downloader, one its
	// plugin declares; other kinds ignore it.
	Protocol string `json:"protocol"`
}

// HealthView is the stored health of a Downloader as shown to users.
type HealthView struct {
	State string `json:"state"`
	Label string `json:"label"`
	Text  string `json:"text"`
	// Cause names why it cannot be reached (doctor causes), when known.
	Cause string `json:"cause,omitempty"`
}

// Add saves a new Downloader and runs then in the same transaction.
func Add(ctx context.Context, s *database.Store, v *secrets.Vault, in Input, by domain.Actor, then ...func(tx *sql.Tx, id int64) error) (domain.Downloader, error) {
	var d domain.Downloader
	if err := fill(in, &d, true); err != nil {
		return d, err
	}
	// A key is trimmed, a password never is: only these two adapters keep a key here.
	if d.Adapter == "sabnzbd" || d.Adapter == "aria2" {
		in.Secret = strings.TrimSpace(in.Secret)
	}
	if d.Adapter == "sabnzbd" && in.Secret == "" {
		return d, ErrKeyNeed
	}
	// qBittorrent needs no key or password when it trusts HolyArrs' address
	// (Bypass authentication for whitelisted subnets or localhost); the
	// engine then sends none, and Health says so if the client does ask.
	if d.Adapter == "qbittorrent" && d.Username != "" && in.Secret == "" {
		return d, ErrQbitPass
	}
	err := s.Write(ctx, func(tx *sql.Tx) error {
		if err := nameUsed(tx, d.Name, 0); err != nil {
			return err
		}
		if err := putSecret(tx, v, &d, in.Secret, by); err != nil {
			return err
		}
		id, err := database.Insert(tx, "downloaders", &d, by)
		if err != nil {
			return err
		}
		for _, f := range then {
			if err := f(tx, id); err != nil {
				return err
			}
		}
		return nil
	})
	return d, err
}

// Change updates the Downloader with the given id.
func Change(ctx context.Context, s *database.Store, v *secrets.Vault, id int64, in Input, by domain.Actor) (domain.Downloader, error) {
	var d domain.Downloader
	err := s.Write(ctx, func(tx *sql.Tx) error {
		if err := database.Get(ctx, tx, "downloaders", id, &d); err != nil {
			return err
		}
		if d.Removed {
			return database.ErrNotFound
		}
		if n, err := pendingAttemptCount(tx, id); err != nil {
			return err
		} else if n > 0 {
			return ErrPendingAttempt
		}
		oldHost, oldCat := hostOf(d.URL), strings.Join(mainCategories(d), "/")
		oldLogin := d.Username != ""
		if err := fill(in, &d, false); err != nil {
			return err
		}
		if d.Adapter == "sabnzbd" || d.Adapter == "aria2" {
			in.Secret = strings.TrimSpace(in.Secret)
		}
		if hostOf(d.URL) != oldHost || !sameCategory(strings.Join(mainCategories(d), "/"), oldCat) {
			n, err := activeCount(tx, id)
			if err != nil {
				return err
			}
			if n > 0 {
				return ErrBusy
			}
		}
		if err := nameUsed(tx, d.Name, id); err != nil {
			return err
		}
		if in.ClearSecret {
			if d.Adapter == "sabnzbd" && in.Secret == "" {
				return ErrKeyNeed
			}
			if err := dropSecret(tx, &d); err != nil {
				return err
			}
		}
		// A user name needs its password, also when none was stored before.
		if d.Adapter == "qbittorrent" && d.Username != "" && d.SecretRef == nil && in.Secret == "" {
			return ErrQbitPass
		}
		// Switching between key and user name keeps no stored secret, so a
		// password is never sent as a key; clearing it means no sign-in.
		if d.Adapter == "qbittorrent" && (d.Username != "") != oldLogin && in.Secret == "" && !in.ClearSecret {
			return ErrQbitKey
		}
		if hostOf(d.URL) != oldHost && d.SecretRef != nil && in.Secret == "" {
			return ErrKeyAgain
		}
		if err := putSecret(tx, v, &d, in.Secret, by); err != nil {
			return err
		}
		d.BackoffUntil, d.FailCount, d.LastError = nil, 0, ""
		if d.State != "disabled" {
			d.State = "ok"
		}
		return database.Update(tx, "downloaders", &d, by)
	})
	return d, err
}

// Remove deletes the Downloader with the given id.
func Remove(ctx context.Context, s *database.Store, id int64, by domain.Actor) error {
	return s.Write(ctx, func(tx *sql.Tx) error {
		var d domain.Downloader
		if err := database.Get(ctx, tx, "downloaders", id, &d); err != nil {
			return err
		}
		if d.Removed {
			return database.ErrNotFound
		}
		if n, err := pendingAttemptCount(tx, id); err != nil {
			return err
		} else if n > 0 {
			return ErrPendingAttempt
		}
		var all int
		if err := tx.QueryRow("SELECT (SELECT count(*) FROM downloads WHERE downloader_id = ?) + (SELECT count(*) FROM downloader_attempts WHERE downloader_id = ?)", id, id).Scan(&all); err != nil {
			return err
		}
		active, err := activeCount(tx, id)
		if err != nil {
			return err
		}
		if active > 0 {
			return ErrBusy
		}
		if err := dropSecret(tx, &d); err != nil {
			return err
		}
		if all == 0 {
			_, err := tx.Exec("DELETE FROM downloaders WHERE id = ?", id)
			return err
		}
		d.Removed, d.State = true, "disabled"
		d.Name = d.Name + " (removed " + strconv.FormatInt(id, 10) + ")"
		if err := database.Update(tx, "downloaders", &d, by); err != nil {
			return err
		}
		// A failed or vanished download has nothing left to change in a removed
		// Downloader and no button could end it, so it is closed with it. A download
		// that failed for dangerous files keeps its reason: Sources still blocks it by that.
		_, err = tx.Exec(`UPDATE downloads SET state = 'cleaned', cleaned_at = ?, updated_at = ?,
			state_reason = CASE WHEN state_reason LIKE 'dangerous files%' THEN state_reason ELSE 'the Downloader was removed' END
			WHERE downloader_id = ? AND state IN ('failed', 'vanished')`,
			database.FormatTime(time.Now()), database.FormatTime(time.Now()), id)
		return err
	})
}

// SetPaused pauses or resumes the Downloader with the given id.
func SetPaused(ctx context.Context, s *database.Store, id int64, paused bool, by domain.Actor) (domain.Downloader, error) {
	var d domain.Downloader
	err := s.Write(ctx, func(tx *sql.Tx) error {
		if err := database.Get(ctx, tx, "downloaders", id, &d); err != nil {
			return err
		}
		if d.Removed {
			return database.ErrNotFound
		}
		if paused {
			d.State = "disabled"
		} else {
			d.State, d.BackoffUntil, d.FailCount, d.LastError = "ok", nil, 0, ""
		}
		return database.Update(tx, "downloaders", &d, by)
	})
	return d, err
}

// HealthOf builds the health view of d as of now.
// A known cause of the last error is said in its own line, the same one the
// Test button gives.
func HealthOf(d domain.Downloader, now time.Time) HealthView {
	cause := doctor.OfText(d.LastError)
	line := doctor.LineOf(d.LastError)
	switch {
	case d.State == "disabled":
		return HealthView{"paused", "Paused", "Paused by you: HolyArrs sends nothing new to it. Downloads already there are still followed.", ""}
	case d.State == "auth_failed":
		return HealthView{"sign_in_refused", "Sign-in refused", doctor.Line(doctor.Auth), string(doctor.Auth)}
	case d.BackoffUntil != nil && d.BackoffUntil.After(now):
		if line != "" {
			return HealthView{"resting", "Resting", line, string(cause)}
		}
		// The raw error stays in the log; the line is plain words.
		return HealthView{"resting", "Resting", "It did not answer, so HolyArrs waits until " + d.BackoffUntil.UTC().Format("15:04 UTC") + " before sending to it again.", ""}
	case d.State == "unreachable":
		if line != "" {
			return HealthView{"not_answering", "Not answering", line, string(cause)}
		}
		return HealthView{"not_answering", "Not answering", "It did not answer the last check. The log has the details.", ""}
	}
	if cause == doctor.Category && line != "" {
		return HealthView{"working", "Working", line, string(cause)}
	}
	return HealthView{"working", "Working", "", ""}
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return filepath.Clean(strings.TrimSpace(raw))
	}
	return u.Scheme + "://" + u.Host
}

func absPath(p string) bool {
	return strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\\`) || len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

func fill(in Input, d *domain.Downloader, isNew bool) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 80 {
		return ErrName
	}
	d.Name = name
	if isNew || in.Adapter != "" {
		switch in.Adapter {
		case "qbittorrent", "transmission", "deluge", "rtorrent", "aria2", "builtin":
			d.Protocol = "torrent"
		case "sabnzbd", "nzbget", "plugin-usenet":
			d.Protocol = "usenet"
		case "plugin-torrent":
			d.Protocol = "torrent"
		case "plugin":
			if isNew {
				d.Protocol = in.Protocol
			} else if in.Protocol != "" && in.Protocol != d.Protocol {
				return ErrAdapter
			}
		default:
			return ErrAdapter
		}
		if !isNew && in.Adapter != d.Adapter {
			return ErrAdapter
		}
		d.Adapter = in.Adapter
	}
	if raw := strings.TrimSpace(in.URL); d.Adapter == "builtin" && (raw != "" || isNew) {
		clean, err := checkBuiltinSaveDir(raw, "")
		if err != nil {
			return err
		}
		d.URL = clean
	} else if PluginAdapter(d.Adapter) && (raw != "" || isNew) {
		if _, ok := PluginID(raw); !ok {
			return ErrURL
		}
		d.URL = raw
		if id, _ := PluginID(d.URL); d.Adapter == "plugin" && !sources.PluginTypeOK(id, d.Protocol) {
			return ErrAdapter
		}
	} else if raw != "" || isNew {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" {
			return ErrURL
		}
		if err := outbound.HostErr(u.Host, ErrURL); err != nil {
			return err
		}
		d.URL = strings.TrimRight(raw, "/")
	}
	if in.Username != nil {
		if len(*in.Username) > 100 {
			return ErrUsername
		}
		d.Username = strings.TrimSpace(*in.Username)
	}
	if in.Category != nil {
		c, err := checkCategory(*in.Category, d.Adapter)
		if err != nil {
			return err
		}
		if c == "" {
			return ErrCategory
		}
		d.Category = c
	} else if isNew {
		d.Category = "holyarrs"
	}
	for _, k := range []struct {
		in  *string
		out *string
	}{{in.CategoryMovies, &d.CategoryMovies}, {in.CategoryShows, &d.CategoryShows}, {in.CategoryMusic, &d.CategoryMusic}} {
		if k.in == nil {
			continue
		}
		c, err := checkCategory(*k.in, d.Adapter)
		if err != nil {
			return err
		}
		*k.out = c
	}
	if in.Priority != nil {
		if *in.Priority < 1 || *in.Priority > 50 {
			return ErrPriority
		}
		d.Priority = *in.Priority
	} else if isNew {
		d.Priority = 1
	}
	if in.PathMap != nil {
		for _, p := range in.PathMap {
			if !absPath(strings.TrimSpace(p.Theirs)) || !absPath(strings.TrimSpace(p.Ours)) {
				return ErrPathMap
			}
		}
		d.PathMap = in.PathMap
	} else if isNew {
		d.PathMap = []domain.PathMap{}
	}
	if in.AllowLocal != nil {
		d.AllowLocal = *in.AllowLocal
	}
	if in.Writable != nil {
		d.Writable = *in.Writable
	} else if isNew {
		d.Writable = true
	}
	if in.ClearFinished != nil {
		d.ClearFinished = *in.ClearFinished
	} else if isNew {
		d.ClearFinished = true
	}
	if in.Tags != nil || isNew || d.Tags == nil {
		d.Tags = mediafiles.CleanTags(in.Tags)
	}
	if isNew {
		d.AfterImport, d.State = "leave", "ok"
	}
	if in.OwnOnly != nil {
		d.OwnOnly = *in.OwnOnly
	}
	if in.CategoryAfterImport != nil {
		c, err := checkCategory(*in.CategoryAfterImport, d.Adapter)
		if err != nil {
			return err
		}
		d.CategoryAfterImport = c
	}
	if in.AfterImportPerType != nil {
		d.AfterImportPerType = *in.AfterImportPerType
	}
	if in.CategoryAfterImportMovies != nil {
		c, err := checkCategory(*in.CategoryAfterImportMovies, d.Adapter)
		if err != nil {
			return err
		}
		d.CategoryAfterImportMovies = c
	}
	if in.CategoryAfterImportShows != nil {
		c, err := checkCategory(*in.CategoryAfterImportShows, d.Adapter)
		if err != nil {
			return err
		}
		d.CategoryAfterImportShows = c
	}
	if in.CategoryAfterImportMusic != nil {
		c, err := checkCategory(*in.CategoryAfterImportMusic, d.Adapter)
		if err != nil {
			return err
		}
		d.CategoryAfterImportMusic = c
	}
	if in.CategoryAfterReplace != nil {
		c, err := checkCategory(*in.CategoryAfterReplace, d.Adapter)
		if err != nil {
			return err
		}
		d.CategoryAfterReplace = c
	}
	if err := checkAfterImport(*d); err != nil {
		return err
	}
	if in.AfterSeeding != nil {
		return applySeeding(*in.AfterSeeding, d)
	}
	return nil
}

func nameUsed(tx *sql.Tx, name string, id int64) error {
	var n int
	if err := tx.QueryRow("SELECT count(*) FROM downloaders WHERE name = ? COLLATE NOCASE AND id != ? AND removed = 0", name, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrNameUsed
	}
	return nil
}

func putSecret(tx *sql.Tx, v *secrets.Vault, d *domain.Downloader, plain string, by domain.Actor) error {
	if plain == "" {
		return nil
	}
	if v == nil {
		return ErrNoVault
	}
	if err := dropSecret(tx, d); err != nil {
		return err
	}
	id, err := v.PutTx(tx, "downloader_secret", plain, by)
	d.SecretRef = &id
	return err
}

func dropSecret(tx *sql.Tx, d *domain.Downloader) error {
	if d.SecretRef == nil {
		return nil
	}
	if _, err := tx.Exec("DELETE FROM secrets WHERE id = ?", *d.SecretRef); err != nil {
		return err
	}
	d.SecretRef = nil
	return nil
}

func activeCount(tx *sql.Tx, id int64) (int, error) {
	var n int
	err := tx.QueryRow("SELECT count(*) FROM downloads WHERE downloader_id = ? AND state IN ("+activeStates+")", id).Scan(&n)
	return n, err
}

// checkCategory trims a category and checks it; "" is returned as is.
func checkCategory(raw, adapter string) (string, error) {
	c := strings.TrimSpace(raw)
	if c == "" {
		return "", nil
	}
	if len(c) > 64 || strings.ContainsAny(c, `/\`) {
		return "", ErrCategory
	}
	if adapter == "deluge" && strings.Trim(c, "abcdefghijklmnopqrstuvwxyz0123456789_.-") != "" {
		return "", ErrDelugeLabel
	}
	if (adapter == "aria2" || adapter == "builtin") && (c == "." || c == ".." || strings.ContainsAny(c, `:*?"<>|`) || strings.ContainsFunc(c, func(r rune) bool { return r < 0x20 || r == 0x7f })) {
		return "", ErrAria2Folder
	}
	return c, nil
}

// checkAfterImport refuses a category after import on anything but
// qBittorrent, and one that is a main category.
func checkAfterImport(d domain.Downloader) error {
	for _, c := range []string{d.CategoryAfterImport, d.CategoryAfterImportMovies, d.CategoryAfterImportShows, d.CategoryAfterImportMusic, d.CategoryAfterReplace} {
		if c == "" {
			continue
		}
		if d.Adapter != "qbittorrent" {
			return ErrAfterImportCategory
		}
		if hasCategory(mainCategories(d), c) {
			return ErrAfterImportSame
		}
	}
	if d.AfterImportPerType && d.Adapter != "qbittorrent" {
		return ErrAfterImportCategory
	}
	return nil
}

// mainCategories are the categories new items go to, without the one after import.
func mainCategories(d domain.Downloader) []string {
	d.CategoryAfterImport = ""
	d.CategoryAfterImportMovies, d.CategoryAfterImportShows, d.CategoryAfterImportMusic = "", "", ""
	d.CategoryAfterReplace = ""
	return d.Categories()
}
