package subtitles

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// When a want applies, by the audio of each File. Empty: always.
const (
	AudioMissing = "missing" // only when the File has no audio in the language
	AudioPresent = "present" // only when the File has audio in the language
)

// fileAudio is what was read of a File's own audio tracks. The Version's audio
// languages and the file name are never used here: they are not proof.
type fileAudio struct {
	languages []string
	// all says every audio track was read and names a language.
	all bool
}

// audioOf reads the audio facts kept in a File's media info.
func audioOf(mediaInfo map[string]any) fileAudio {
	var a fileAudio
	list, _ := mediaInfo["audio_languages"].([]any)
	for _, v := range list {
		if s, ok := v.(string); ok {
			if code := NormLanguage(s); code != "" {
				a.languages = append(a.languages, baseOf(code))
			}
		}
	}
	unknown, read := mediaInfo["audio_unknown"].(bool)
	a.all = read && !unknown && len(a.languages) > 0 && len(a.languages) == len(list)
	return a
}

// judged is the audio a want is judged by. A track with no language tag is
// kept in the File's facts under the container's default (English for
// Matroska), which is a guess, so the video is asked whether it has one.
func judged(video string, mediaInfo map[string]any, wants []Want) fileAudio {
	a := audioOf(mediaInfo)
	if !conditional(wants) {
		return a
	}
	if info, err := mediafiles.Inspect(video); err == nil {
		a = a.unguessed(info.AudioUntagged, info.AudioLanguages)
	}
	return a
}

// unguessed takes an untagged track's default language back out, unless
// another track names it.
func (a fileAudio) unguessed(untagged string, tagged []string) fileAudio {
	if untagged == "" {
		return a
	}
	a.all = false
	same := func(l string) bool { return baseOf(NormLanguage(l)) == baseOf(NormLanguage(untagged)) }
	if !slices.ContainsFunc(tagged, same) {
		a.languages = slices.DeleteFunc(slices.Clone(a.languages), same)
	}
	return a
}

func conditional(wants []Want) bool {
	return slices.ContainsFunc(wants, func(w Want) bool { return w.Audio != "" })
}

// applies reports whether w is wanted for a File with this audio. A want is
// only dropped on proof: a track in the language, or, for the opposite
// condition, every track read and none in it. Audio tags rarely name a region,
// so pt-br audio and pt audio count as the same language.
func (a fileAudio) applies(w Want) bool {
	has := slices.Contains(a.languages, baseOf(w.Language))
	switch w.Audio {
	case AudioMissing:
		return !has
	case AudioPresent:
		return has || !a.all
	}
	return true
}

// wanted returns the wants that apply to a File with this audio.
func (a fileAudio) wanted(ws []Want) []Want {
	out := []Want{}
	for _, w := range ws {
		if a.applies(w) {
			out = append(out, w)
		}
	}
	return out
}

// lookKey is what a look records, from the stored facts alone, to tell later
// whether it is out of date: the
// wish, and for a wish with an audio condition also the audio it was judged by.
func lookKey(wants []Want, a fileAudio) string {
	b, _ := json.Marshal(wants)
	if !conditional(wants) {
		return string(b)
	}
	key := string(b) + " audio:" + strings.Join(a.languages, ",")
	if !a.all {
		key += "?"
	}
	return key
}
