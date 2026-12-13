---
title: Subtitles
description: Pick your subtitle languages, see which movies and episodes are missing one, and fix or replace subtitles.
level: Setup
sidebar: { order: 3 }
---

Pick your subtitle languages once. HolyArrs reads what your files already have and lists what is missing.

Only staff see subtitles. Changing settings needs the **Change settings** permission. Music has no subtitles.

## Set your languages

1. Open **Settings > Subtitles**.
2. Under the default languages, add each language you want, such as English and Spanish.
3. For each language, set **Subtitle type**, **Search for it** and **Only foreign-language parts** (see [Languages](#languages)).
4. To use other languages for shows, tick **Use other languages for shows** and set them under **Shows**. The first list is then for movies only. An empty list means no subtitles for shows.
5. Click **Save**. You should see **Library > Missing subtitles** fill in. HolyArrs reads every file you have and asks no site.
6. Click **Add a Subtitle site**, pick the site, fill in **Your account** if it asks, and save. You should see the result of a test search right away.

Files brought in with **Import a library** are read the same way.

## Turn search off for movies or shows

In **Settings > Subtitles**, untick **Search subtitles for movies** or **Search subtitles for shows**, then click **Save**. HolyArrs stops looking for that whole kind, including titles you add later and titles with languages of their own. They also leave **Library > Missing subtitles**. Subtitle files you already have stay where they are, and your per-title languages come back when you tick the box again.

## See what is missing

Open **Library > Missing subtitles**. Each row is a movie or episode that lacks a subtitle, with the reason (not looked for yet, not found yet, or nothing over the Pass mark yet) and the next try. A title removed from the Library is left out, even when its files stay on disk.

- Filter by language, by movies or episodes, and by title. The page address keeps your filters, so you can bookmark a view.
- **Search all** searches every row in the filtered list and shows progress.
- **Search** on a row searches that one file.

## Fix one movie or episode

A movie page has a **Subtitles** card. A show page has one for the whole show. Each episode with a file has a **Subtitles** button on its row.

| Control | What it does |
|---|---|
| **Languages** | Shows what this title wants and where it comes from: the default languages, the show, or its own. **Change** switches to its own list. An empty own list means no subtitles. |
| **Look for subtitles** | Searches for what is missing now. |
| **Choose a subtitle** | Lists every result from every site with its score out of 100 and what matched. **Choose** saves it, whatever its score. |
| **Sync fix** | For subtitles HolyArrs saved. Shifts every line by up to 10 minutes, changes the frame rate (such as 25 to 23.976), or both. Through the API it can also shift by a different amount from set points on, for a cut that adds or removes scenes. The old file goes to the holding folder. **Undo sync** shows next to it after a fix and puts the old file back, while it's still in the holding folder. The synced file then goes to the holding folder, so nothing is lost, and an earlier fix can be undone in turn. History shows the undo. |
| **Clean** | For SRT subtitles HolyArrs saved. Runs the cleanup steps again with today's settings. **Clean all** does every subtitle of the title. The text before goes to the holding folder. |
| **Translate** | Next to a missing language, when a translator is set up. Pick a text subtitle beside the video or inside it, and your translator makes the missing one. |
| **Turn down** | For subtitles HolyArrs saved. The file goes to the holding folder, that subtitle is never picked again for this file, and HolyArrs looks for another. |

A subtitle no person made carries a label: **Translated**, **Partly translated** (some lines kept the original language), **AI-translated** or **Machine-translated** (a site's own machine-made file), or **Written from the audio** (made by a plugin site, for example by speech-to-text). Picture subtitles inside the video are marked **Picture** and can't be translated.

Each subtitle shows its language, kind (normal, hearing-impaired or forced), source (inside the video, beside it, a site, or chosen by hand), score and file name. Everything that happens shows in the title's **History** under Subtitles, and [Alerts](../users/alerts.md) can tell you too.

## Choices

### Languages

| Option | Choices |
|---|---|
| **Hearing-impaired** | Normal (a hearing-impaired subtitle also counts), Hearing-impaired only (waits for one with sound descriptions), or Either. |
| **Forced only** | Only the lines for foreign speech and signs. |
| **Search for it** | Always (the default), Only without audio in this language, or Only with audio in this language. Judged file by file, so episodes of one show can differ. |
| **Translate from** | Shows once a translator is set up. When no subtitle in this language is found, your translator makes one from this language. |

Up to 10 languages. A language can appear twice only if one is full and the other forced only. With no languages set, HolyArrs looks for nothing.

For **Search for it**, HolyArrs goes by the audio tracks it read from the file, never by the file name or the Version. If it could not read them, the language stays wanted. **Choose a subtitle** still lists every language, so you can save one by hand. Audio tracks rarely name a region, so Portuguese audio counts for Portuguese (Brazil) too. An import from Bazarr brings its **Search only when** choices with it.

### Where subtitles are saved

Next to the video: the video's name, the language, then `.hi` (or `.cc`, `.sdh`) or `.forced`, then the format.

```
Movie (2020).en.srt
Movie (2020).es.hi.srt
Movie (2020).fr.forced.ass
```

- HolyArrs never overwrites a subtitle file it did not save. That file counts as there.
- A subtitle HolyArrs replaces goes to the holding folder first.
- **Rename files** moves subtitles with their video. If the new name is taken, that subtitle stays and says why.
- Deleting a title with its files sends its subtitles to the holding folder too.
- Every saved subtitle is UTF-8. A file in an older encoding is read in the one that suits its language, such as Windows-1250 or ISO-8859-2 for Polish, GBK or Big5 for Chinese, and Windows-1251 or KOI8-R for Russian. A language without its own old encodings is read as Windows-1252.

Portuguese (Brazil) has its own files, `Movie (2020).pt-BR.srt`. Older `.pt` files stay where they are, so both can sit next to the video.

### Cleanup

In **Settings > Subtitles > Cleanup**, pick what HolyArrs takes out of each SRT subtitle it saves. **Steps for** picks the language: **All languages** covers each language without its own steps, and picking a language gives it its own. A Brazilian Portuguese subtitle uses Portuguese's steps when it has none of its own.

| Step | What it does |
|---|---|
| **Remove ad and credit lines** | On by default. Takes out lines such as "Subtitles by", subtitle site names and web addresses with a call to visit them, in the first and last six lines only. Each language has its own words. A web address alone stays, since it may be said in the film. |
| **Remove hearing-impaired text** | Sounds in square brackets, music notes, notes in capitals in round brackets such as (SIGHS), and speaker names such as JOHN:. An aside in round brackets stays, and so does a clock time such as 10:30. A file written in capitals keeps its speaker names. |
| **Remove formatting tags** | `<i>`, `<b>`, `{n8}` and the like. |
| **Remove emoji** | Music notes stay. |
| **Fix l and I mix-ups** | Common mistakes from subtitles read off discs, such as lt's for It's. |
| **Fix files written in all capitals** | Only when nearly the whole file is in capitals. One shouted line in a normal file stays. |
| **Fix spacing and punctuation** | Double spaces, and spaces before punctuation. French keeps its space before ? and !. |
| **Fix overlapping lines** | Each line ends two frames (84 ms) before the next one starts. |

- A hearing-impaired subtitle you asked for keeps its sound notes. A forced subtitle keeps its notes and its capitals.
- The subtitle as fetched waits in the holding folder and goes once its holding days are over. **Clean** on a subtitle puts the text before it there too.
- History says what was removed, which steps ran and which were skipped for that file.
- If a cleaned file would not read back the same, HolyArrs saves it as fetched.
- **Clean every subtitle now** runs the cleanup on every SRT subtitle HolyArrs saved in the Library, as a background job.

### Translate subtitles

In **Settings > Subtitles > Translate subtitles**, pick your own translator:

| Translator | What to fill in |
|---|---|
| **AI service** | The address of any service that speaks the OpenAI chat API (OpenRouter, OpenAI, Ollama, LM Studio), the model, and a key if it needs one. **Test** lists the models it offers. A local one keeps everything at home. |
| **Lingarr** | The address of your Lingarr server. |

The key is kept encrypted and never shown again. Leave the box empty to keep it, or tick **Remove the saved key**.

**Translate subtitles inside the video by themselves** lets the timed search translate text tracks inside the video. Off, those are translated only when you click **Translate**. Picture tracks are always skipped.

Each subtitle site has **Machine-made subtitles**. Off by default. On, a site's AI or machine-translated files are used only when no file made by a person exists, and a person's file replaces it later.

A plugin can be a subtitle site too, for example one that writes a subtitle from the video's audio. Add it under **Subtitle sites** as **Plugin**, with the address `plugin://` and the plugin's id. Its **Machine-made subtitles** starts on, since everything it makes is machine-made. Order of the stand-ins, when no file made by a person passes:

1. With a translator set up and a subtitle to translate from, HolyArrs translates.
2. Otherwise it uses a plugin site's file written from the audio, then an AI-translated file, then a machine-translated one.

Its file is made from that exact video, so it matches it fully, but it's saved with a score of 45, under any pass mark. In **Choose**, its offer shows and sorts at that same 45, below every passing subtitle made by a person.

A plugin can take an hour on one film, so its file is made in a Job of its own and the subtitle shows as being made until it is saved. Searches queue at most 3 makes at a time; past that, the language waits for a later search. While the scheduled search for missing subtitles runs, makes it asked for wait until it's done, then start. A subtitle you pick in **Choose** is never held back by either. If a subtitle arrives meanwhile, the plugin's file is dropped. If HolyArrs or the plugin restarts partway through, the make carries on by itself once the plugin is back. If the plugin fails, HolyArrs searches again without it and leaves that language for a day.

How scoring works, when HolyArrs searches, and the sites it uses are in [Subtitle scoring and sites](subtitle-scoring.md).

## If it does not work

**Symptom:** nothing is listed as missing.
**Cause:** no language was saved, or the title has an empty own list.
**Fix:** add a language and click **Save**.

**Symptom:** subtitles are out of time.
**Fix:** use **Sync fix**, or raise the Pass mark so only closer matches are saved. HolyArrs does not listen to the sound to line subtitles up.

**Symptom:** a subtitle is wrong.
**Fix:** use **Turn down**.

**Symptom:** an existing subtitle was not replaced.
**Cause:** HolyArrs never overwrites subtitle files it did not save.

## For experts

<details class="ha-more"><summary>Settings reference</summary>

| Setting | Default | Range |
|---|---|---|
| Default languages | none | up to 10 |
| **Hearing-impaired** file ending | `.hi` | `.hi`, `.cc`, `.sdh` |
| **Count subtitles inside the video** | On | On or Off |
| **Leave out picture subtitles** | Off | On or Off |

Scoring, schedule and Sync fix settings are in [Subtitle scoring and sites](subtitle-scoring.md).

</details>

<details class="ha-more"><summary>API</summary>

Every subtitle route is in `http://your-server:6262/api/v1/openapi.json`, under the Subtitles tag. Searches answer with the ids of their Jobs, so a script can follow them. See [API routes](../reference/api-routes.md).

**Sync with breaks.** `POST /api/v1/subtitles/{id}/sync` takes `offset_ms` for one shift, and `breaks` for a shift that changes partway, such as an extended cut, a recap the video left out, or ad gaps in a recording:

```json
{"offset_ms": 500, "breaks": [{"from_ms": 754000, "offset_ms": 4500}, {"from_ms": 1630000, "offset_ms": -500}], "from_fps": 25, "to_fps": 23.976}
```

- `offset_ms` is the shift from 0. Each break's `offset_ms` is the whole shift from its `from_ms` on, not added to the one before.
- `from_ms` is a time in the subtitle as it is now, before any change. The frame-rate change, if any, is applied first.
- A line moves with the break its start falls in, and is never split.
- Where the shift grows, a gap opens and nothing else changes. Where it shrinks, the subtitle has a part the video does not: lines before the break that would start at or after 84 ms before the first line after it are left out, and a line that starts earlier but would run past that point is cut short, so 84 ms stay between them. The lines after a break always stay.
- Limits: up to 50 breaks, rising `from_ms`, a shift at 0 and each jump of at most 10 minutes, and at most an hour in all. A break at 0 can't be sent with a non-zero top-level `offset_ms`. A break with the same shift as the one before is merged into it. Anything else out of range is refused with `409`.
- The saved subtitle's `sync` keeps `offset_ms` as the shift at 0, and adds `breaks` when there is more than one: each holds `from_ms`, `offset_ms`, and `dropped` and `trimmed`, the number of lines left out and cut short there. History lists every break.
- `sync` also holds `original`, where the text from before waits in the holding folder. `POST /api/v1/subtitles/{id}/sync/undo` puts that text back and answers the row from before the fix. It answers `409` when there is no fix to undo or the holding folder was emptied. Subtitles synced before Undo existed have no `original` and can't be undone.

</details>

## Related

- [Subtitle scoring and sites](subtitle-scoring.md)
- [Audio versions](audio-versions.md)
