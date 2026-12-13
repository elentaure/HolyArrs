package migrate

import (
	"slices"
	"sort"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/subtitles"
)

// subtitleSiteKinds maps their subtitle site names to ours.
var subtitleSiteKinds = map[string]string{"podnapisi": "podnapisi", "gestdown": "gestdown", "yifysubtitles": "yifysubtitles",
	"tvsubtitles": "tvsubtitles", "bsplayer": "bsplayer", "napiprojekt": "napiprojekt", "titlovi": "titlovi", "soustitreseu": "soustitreseu",
	"supersubtitles": "supersubtitles"}

// subtitleSitesWithAccount are their names for the sites we have that need
// the person's own account, which an import does not bring.
var subtitleSitesWithAccount = map[string]bool{"opensubtitlescom": true, "subdl": true, "napisy24": true, "assrt": true}

func profileWants(p SubtitleProfile) []SubtitleWant {
	var wants []SubtitleWant
	for _, l := range p.Languages {
		if code := clip(l.Language, 8); code != "" && len(wants) < 20 {
			hi := "normal"
			if l.HI {
				hi = "hi"
			}
			audio := ""
			switch {
			case l.AudioExclude:
				audio = subtitles.AudioMissing
			case l.AudioOnly:
				audio = subtitles.AudioPresent
			}
			wants = append(wants, SubtitleWant{Language: code, HearingImpaired: hi, Forced: l.Forced, Audio: audio})
		}
	}
	return wants
}

func (b *builder) subtitles(s *Snapshot) {
	b.cover("subtitles")
	sub := s.Subtitles
	if sub == nil {
		return
	}
	// The default profile's languages become the default wishes.
	def := num(sub.Defaults["movie_default_profile"])
	if def == 0 {
		def = num(sub.Defaults["serie_default_profile"])
	}
	// A series default that differs from the movie one becomes the shows' own.
	shows := num(sub.Defaults["serie_default_profile"])
	var wants, showWants []SubtitleWant
	used, usedShows := -1, -1
	for i, p := range sub.Profiles {
		if p.ID == def && def != 0 {
			used, wants = i, profileWants(p)
		}
		if p.ID == shows && shows != 0 && shows != def {
			usedShows, showWants = i, profileWants(p)
		}
	}
	// Without a movie default to stand beside, one list covers everything.
	if used < 0 || len(wants) == 0 || len(showWants) == 0 || slices.Equal(wants, showWants) {
		usedShows = -1
	}
	langFrom := b.from("subtitles.languages", -1)
	if used < 0 {
		for _, l := range sub.Languages {
			if code := clip(l, 8); code != "" && len(wants) < 20 {
				wants = append(wants, SubtitleWant{Language: code, HearingImpaired: "normal"})
			}
		}
	} else {
		langFrom = b.from("subtitles.profiles", used)
		if len(sub.Languages) > 0 {
			b.not(GroupSubtitles, b.from("subtitles.languages", -1), strings.Join(sub.Languages, ", "), "the default profile's languages were imported; the other enabled languages are only choices in Bazarr")
		}
	}
	if len(wants) > 0 {
		var names []string
		for _, w := range wants {
			names = append(names, w.Language)
		}
		why := "new movies and shows wish for these languages"
		if usedShows >= 0 {
			why = "new movies wish for these languages"
		}
		b.add(GroupSubtitles, Item{Key: "subtitles:languages", Name: "Default subtitle languages", From: langFrom,
			Detail: strings.Join(names, ", "), Why: why, Subtitles: &SubtitlePlan{Languages: wants}})
	}
	if usedShows >= 0 {
		var names []string
		for _, w := range showWants {
			names = append(names, w.Language)
		}
		b.add(GroupSubtitles, Item{Key: "subtitles:show-languages", Name: "Default subtitle languages for shows", From: b.from("subtitles.profiles", usedShows),
			Detail: strings.Join(names, ", "), Why: "new shows wish for these languages", Subtitles: &SubtitlePlan{Languages: showWants, Shows: true}})
	}
	for i, p := range sub.Profiles {
		if i == used || i == usedShows {
			continue
		}
		b.not(GroupSubtitles, b.from("subtitles.profiles", i), p.Name, "HolyArrs has default languages for movies and shows and a list per title; set this one on the titles that used it")
	}
	for i, pr := range sub.Providers {
		from := b.from("subtitles.providers", i)
		kind := subtitleSiteKinds[strings.ToLower(pr.Kind)]
		if kind == "" {
			why := "HolyArrs has no subtitle site of this kind yet"
			if strings.EqualFold(pr.Kind, "addic7ed") {
				why = "HolyArrs reaches Addic7ed subtitles through Gestdown, with no account; add Gestdown under Settings > Subtitles"
			} else if subtitleSitesWithAccount[strings.ToLower(pr.Kind)] {
				why = "HolyArrs has this site, but it needs your own account, which an import does not bring; add it under Settings > Subtitles"
			}
			b.not(GroupSubtitles, from, pr.Name, why)
			continue
		}
		b.add(GroupSubtitles, Item{Key: "subtitle_site:" + kind, Name: clip(pr.Name, 100), From: from, Detail: "subtitle site " + kind,
			Subtitles: &SubtitlePlan{SiteKind: kind}})
	}
	b.subtitleSearchOff(sub)
	keys := make([]string, 0, len(sub.Defaults))
	for k := range sub.Defaults {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		from := b.from("subtitles.defaults", -1) + "." + k
		switch k {
		case "movie_default_profile", "serie_default_profile":
			if used >= 0 {
				continue
			}
		case "use_sonarr", "use_radarr":
			continue // read above
		}
		b.not(GroupSubtitles, from, k, "no HolyArrs subtitle setting matches it")
	}
}
