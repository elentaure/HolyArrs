package subtitles

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

func TestAudioCondition(t *testing.T) {
	facts := func(unknown bool, langs ...string) map[string]any {
		list := []any{}
		for _, l := range langs {
			list = append(list, l)
		}
		return map[string]any{"audio_languages": list, "audio_unknown": unknown}
	}
	for name, c := range map[string]struct {
		info             map[string]any
		language         string
		missing, present bool // whether the want applies under each condition
	}{
		"has it":              {facts(false, "en", "de"), "de", false, true},
		"lacks it":            {facts(false, "en"), "de", true, false},
		"nothing read":        {nil, "de", true, true},
		"empty list":          {facts(false), "de", true, true},
		"other track unread":  {facts(true, "en"), "de", true, true},
		"named beside unread": {facts(true, "de"), "de", false, true},
		"regional want":       {facts(false, "pt"), "pt-br", false, true},
	} {
		a := audioOf(c.info)
		if got := a.applies(Want{Language: c.language, Audio: AudioMissing}); got != c.missing {
			t.Errorf("%s: missing applies = %v", name, got)
		}
		if got := a.applies(Want{Language: c.language, Audio: AudioPresent}); got != c.present {
			t.Errorf("%s: present applies = %v", name, got)
		}
		if !a.applies(Want{Language: c.language}) {
			t.Errorf("%s: an unconditional want was dropped", name)
		}
	}
}

// The default language of an untagged track is not proof of what it holds.
func TestAudioUntaggedDefault(t *testing.T) {
	stored := map[string]any{"audio_languages": []any{"en"}, "audio_unknown": false}
	en := Want{Language: "en", Audio: AudioMissing}
	ja := Want{Language: "ja", Audio: AudioPresent}
	guessed := audioOf(stored).unguessed("eng", nil)
	if !guessed.applies(en) || !guessed.applies(ja) {
		t.Errorf("a guessed English track dropped a want: %+v", guessed)
	}
	if tagged := audioOf(stored).unguessed("eng", []string{"en"}); tagged.applies(en) || !tagged.applies(ja) {
		t.Errorf("a tagged English track beside an untagged one: %+v", tagged)
	}
}

func TestCleanWantsAudio(t *testing.T) {
	got, err := CleanWants([]Want{{Language: "de", Audio: "always"}, {Language: "en", Audio: AudioMissing}})
	if err != nil || got[0].Audio != "" || got[1].Audio != AudioMissing {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := CleanWants([]Want{{Language: "de", Audio: "sometimes"}}); err == nil {
		t.Fatal("an unknown condition was accepted")
	}
}

// A conditional want is not listed for a File whose audio rules it out, and a
// File read again with other audio is looked at again.
func TestLookAudioCondition(t *testing.T) {
	f := newFix(t)
	ctx := context.Background()
	s := &Service{Store: f.st}
	setAudio := func(lang string) {
		t.Helper()
		if err := f.st.Write(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE files SET media_info = json_set(coalesce(media_info, '{}'), '$.audio_languages', json_array(?), '$.audio_unknown', json('false')) WHERE id = ?`, lang, f.movieFile)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	wishAll(t, f, Want{Language: "de", Audio: AudioMissing}, Want{Language: "de", Forced: true})
	forced := func(st Status) []bool {
		var out []bool
		for _, m := range st.Missing {
			out = append(out, m.Forced)
		}
		return out
	}
	stale := func() bool {
		t.Helper()
		ids, err := s.staleFiles(ctx, 50, nil, map[int64]bool{})
		if err != nil {
			t.Fatal(err)
		}
		return slices.Contains(ids, f.movieFile)
	}

	setAudio("de")
	st, err := s.Look(ctx, f.movieFile, domain.System)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(forced(st), []bool{true}) {
		t.Fatalf("German audio: %+v", st.Missing)
	}
	if stale() {
		t.Fatal("stale right after a look")
	}
	setAudio("en")
	if !stale() {
		t.Fatal("new audio did not ask for another look")
	}
	if st, err = s.Look(ctx, f.movieFile, domain.System); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(forced(st), []bool{false, true}) {
		t.Fatalf("English audio: %+v", st.Missing)
	}
}
