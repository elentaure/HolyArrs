# Changelog

All notable changes to HolyArrs are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]
### Added
- Each subtitle language can be searched for always, only when a file has no audio in that language, or only when it does, judged file by file from its audio tracks. An import from Bazarr keeps this choice. ([#1941](https://github.com/HolyArrs/HolyArrs/issues/1941)) [@lantura] [@Jaylouisw]
- Subscribe to your Calendar from Google Calendar, Apple Calendar or Thunderbird: make your own link under My account. It reads the Calendar only, follows your age limit, and you can remove it at any time. ([#1956](https://github.com/HolyArrs/HolyArrs/issues/1956)) [@baptiste-gislot]
- Movie and show requests each have their own auto-approve switch. ([#1958](https://github.com/HolyArrs/HolyArrs/issues/1958))
- HolyArrs is now in 75 languages, with 25 new ones: Urdu, Pashto, Marathi, Gujarati, Kannada, Punjabi, Nepali, Sinhala, Burmese, Khmer, Amharic, Swahili, Zulu, Afrikaans, Uzbek, Kazakh, Azerbaijani, Georgian, Armenian, Mongolian, Albanian, Macedonian, Galician, Welsh and French (Canada).
- Stalled and dead torrents can stay in your Downloader to keep seeding: turn off Remove stalled and dead torrents too, or tag one torrent holyarrs-keep so it is never given up on for stalling. ([#1867](https://github.com/HolyArrs/HolyArrs/issues/1867)) [@jcharette]
- Traits brought from your old apps can be renamed, from the trait's menu or the API. Their tests and points in Pick rules stay, and a later import keeps your name. ([#1980](https://github.com/HolyArrs/HolyArrs/issues/1980)) [@lantura]
### Fixed
- A subtitle site at its limit no longer marks unsearched titles "none good enough"; they are searched again once the site is back. ([#2101](https://github.com/HolyArrs/HolyArrs/issues/2101)) [@michaelmassoni]
- Saving a Version and refreshing a movie's details no longer wait for the Library rescan or other file work to finish. ([#1982](https://github.com/HolyArrs/HolyArrs/issues/1982)) [sittingmongoose]
- With a language wanted and the original language turned off, a MULTI release is only downloaded when your indexer lists a wanted audio language, and those lists are read in more formats. ([#1789](https://github.com/HolyArrs/HolyArrs/issues/1789)) [@Krangh1337]
- Episodes and seasons you turned off are no longer marked as wanting a better copy when you change a show's Keep up to date. Turning an episode or season on or off now starts or stops the search for a better copy straight away. Saving the show again puts wrongly marked episodes back to In Library. ([#2065](https://github.com/HolyArrs/HolyArrs/issues/2065)) [@lantura]
- Deleting a show, season, episodes, movie or album with its files now takes the artwork and metadata your media server wrote too, so the emptied folder no longer stays behind in Jellyfin, Emby, Plex or Kodi. ([#2063](https://github.com/HolyArrs/HolyArrs/issues/2063)) [@lantura]
- Adding HolyArrs to a phone's home screen now names it HolyArrs, not "Home Â· HolyArrs". ([#1859](https://github.com/HolyArrs/HolyArrs/issues/1859)) [@JefCurtis]
- The seeder check no longer downloads any .torrent file during a search; it checks only releases that pass your Pick rules and already have an info hash, so it stops using up a tracker's daily download limit. ([#2048](https://github.com/HolyArrs/HolyArrs/issues/2048)) [@brydenryder1987-cyber]
- Shows on TheTVDB details work without a TheTVDB key of your own: HolyArrs reads TheTVDB through its metadata server, and shows imported from Sonarr come in on TheTVDB so their episode numbers match the file names. ([#482](https://github.com/HolyArrs/HolyArrs/issues/482)) [sittingmongoose]
- Approved requests go to your default Library folder when no request folder is set. ([#2055](https://github.com/HolyArrs/HolyArrs/issues/2055))
- Movies and shows added through the arr API with no folder go to your default Library folder. ([#2055](https://github.com/HolyArrs/HolyArrs/issues/2055))
- Shows imported from Sonarr no longer leave files unattached, or put them on the wrong episode, when TheTVDB and TMDB number episodes differently. ([#2009](https://github.com/HolyArrs/HolyArrs/issues/2009)) [sittingmongoose]
- Rescan finds a file or folder whose name on disk changed only in upper and lower case, on Linux. ([#2057](https://github.com/HolyArrs/HolyArrs/issues/2057)) [@lantura]
- A Source that fails now says why in the container log, so a failing Prowlarr site can be traced. ([#1871](https://github.com/HolyArrs/HolyArrs/issues/1871)) [@loadamasta]
- The container log shows each step while HolyArrs updates its data. ([#1324](https://github.com/HolyArrs/HolyArrs/issues/1324))
- Feed checks no longer grab movies that aren't kept up to date. ([#1705](https://github.com/HolyArrs/HolyArrs/issues/1705)) [@ahatzz11]
- Renaming a file keeps its release group when the release name ends in an indexer tag. ([#1706](https://github.com/HolyArrs/HolyArrs/issues/1706)) [@ahatzz11]
- Small look fixes: the page no longer shifts sideways while it loads, button labels never split mid-word, a cover that fails to load no longer leaves a broken box, "Today" in This week uses the theme's red, and reviewer initials are easier to read.

## [1.3.32] - 2026-12-08
### Added
- The desktop selection bar has a Tags menu: add, remove, replace. ([#1692](https://github.com/HolyArrs/HolyArrs/issues/1692)) [@hateitwtf]
### Fixed
- Rename files also renames movie folders to your folder pattern. ([#1633](https://github.com/HolyArrs/HolyArrs/issues/1633)) [kenzie.zero, @Jaylouisw]
- Albums of a removed artist no longer count as missing. ([#1561](https://github.com/HolyArrs/HolyArrs/issues/1561))
- A copy whose file is gone can be removed. ([#1553](https://github.com/HolyArrs/HolyArrs/issues/1553)) [MJ-83]
- Connecting Prowlarr no longer adds the same site twice. ([#1689](https://github.com/HolyArrs/HolyArrs/issues/1689)) [@VladyslavKochetkov]
- Import skips a Library folder it can't open instead of stopping. ([#1688](https://github.com/HolyArrs/HolyArrs/issues/1688)) [@VladyslavKochetkov, @Jaylouisw]
- Search now on a Look only folder says why at once. ([#1687](https://github.com/HolyArrs/HolyArrs/issues/1687)) [@VladyslavKochetkov, @Jaylouisw]
### Security
- Odd characters in one entry no longer break a whole answer from another app. (GHSA-3hg6-f6j6-8273) [@NurstarK]
- Very short values from an old app no longer stop an import. (GHSA-fxmv-4m7v-w29q) [@NurstarK]
- Plugin pre-release versions are ordered correctly. (GHSA-rjf2-vq5v-fm5c) [@NurstarK]
### Thanks
Thanks to [@NurstarK](https://github.com/NurstarK) for the security reports, and to [@VladyslavKochetkov](https://github.com/VladyslavKochetkov), [@Jaylouisw](https://github.com/Jaylouisw), [@hateitwtf](https://github.com/hateitwtf), kenzie.zero and MJ-83 for the fixes and reports.

## [1.3.31] - 2026-12-08
### Added
- Nyaa is a built-in site, for search and the newest list. ([#1183](https://github.com/HolyArrs/HolyArrs/issues/1183)) [@Sekaiji]
- A failed download can keep waiting when nothing else passes. ([#1179](https://github.com/HolyArrs/HolyArrs/issues/1179)) [@Sekaiji]
- Files can be deleted at once, skipping the holding folder. ([#1578](https://github.com/HolyArrs/HolyArrs/issues/1578)) [@andrewdunndev]
- Pick rules can keep a trait the current file has. ([#1577](https://github.com/HolyArrs/HolyArrs/issues/1577)) [@andrewdunndev]
- The hardlink warning offers "Copying is expected". ([#1579](https://github.com/HolyArrs/HolyArrs/issues/1579)) [@andrewdunndev]
- Asks API shows download progress on approved asks. ([#1593](https://github.com/HolyArrs/HolyArrs/issues/1593)) [@NotCavnfox]
- Telegram alerts send the poster as a photo. ([#1559](https://github.com/HolyArrs/HolyArrs/issues/1559)) [@JefCurtis]
- Fake-IP proxies can reach the built-in picture and detail hosts, opt-in. ([#1508](https://github.com/HolyArrs/HolyArrs/issues/1508)) [@hateitwtf]
### Fixed
- A single-episode release goes to the episode its name names. ([#1599](https://github.com/HolyArrs/HolyArrs/issues/1599)) [@wlatic, @Jaylouisw]
### Changed
- Downloading is blue; Done and seeding stay green. ([#1528](https://github.com/HolyArrs/HolyArrs/issues/1528)) [@JulianAtkins]
### Thanks
Thanks to [@Sekaiji](https://github.com/Sekaiji), [@andrewdunndev](https://github.com/andrewdunndev), [@wlatic](https://github.com/wlatic), [@Jaylouisw](https://github.com/Jaylouisw), [@NotCavnfox](https://github.com/NotCavnfox), [@JefCurtis](https://github.com/JefCurtis), [@JulianAtkins](https://github.com/JulianAtkins) and [@hateitwtf](https://github.com/hateitwtf) for the fixes and reports.

New and updated community plugins since 1.3.30: the sources.import-check scope by [@futureaeons](https://github.com/futureaeons).

## [1.3.30] - 2026-12-08
### Added
- A show's settings let you change where its details come from. ([#1617](https://github.com/HolyArrs/HolyArrs/issues/1617)) [@tarasifua]
### Fixed
- Movie lookups by TMDB or IMDb id work in the arr API. ([#1585](https://github.com/HolyArrs/HolyArrs/issues/1585)) [@TechnicaVivunt, @Jaylouisw, @NotCavnfox]
- Banners already seen come back at once. ([#1540](https://github.com/HolyArrs/HolyArrs/issues/1540)) [@bakman2]
- A failed download that was replaced still reads Failed. ([#1591](https://github.com/HolyArrs/HolyArrs/issues/1591)) [@NotCavnfox]
- Search now says when there was nothing to search for. ([#1592](https://github.com/HolyArrs/HolyArrs/issues/1592)) [@NotCavnfox]
- Old double-episode files now count for both episodes. ([#1605](https://github.com/HolyArrs/HolyArrs/issues/1605)) [@golgoth85, @Jaylouisw]
- Season packs with a split finale are no longer refused. ([#1616](https://github.com/HolyArrs/HolyArrs/issues/1616)) [@tarasifua]
- Grabs under local names or year ranges leave Review. ([#1618](https://github.com/HolyArrs/HolyArrs/issues/1618)) [@golgoth85, @mbartsch, @Jaylouisw]
- Files named .mkv.ts are imported as .mkv. ([#1615](https://github.com/HolyArrs/HolyArrs/issues/1615)) [@elminpl, @mbartsch]
- Home counts all your requests, past the first 200. ([#1619](https://github.com/HolyArrs/HolyArrs/issues/1619)) [@almostepic89]
- No tracker warning while one tracker still answers. ([#1643](https://github.com/HolyArrs/HolyArrs/issues/1643)) [@NotCavnfox]
- Chinese and Cantonese releases match Chinese-language titles. ([#1675](https://github.com/HolyArrs/HolyArrs/issues/1675)) [@wai-lau, @Jaylouisw]
- History shows warnings as Warning, not Failed. ([#1554](https://github.com/HolyArrs/HolyArrs/issues/1554)) [MJ-83, @mbartsch]
- Settings search finds Clean-up rules and Leaving soon. ([#1555](https://github.com/HolyArrs/HolyArrs/issues/1555)) [@jcharette]
- Library filter counts and title searches are faster. ([#1682](https://github.com/HolyArrs/HolyArrs/issues/1682), [#1683](https://github.com/HolyArrs/HolyArrs/issues/1683)) [@jcharette]
### Thanks
Thanks to [@NotCavnfox](https://github.com/NotCavnfox), [@mbartsch](https://github.com/mbartsch), [@jcharette](https://github.com/jcharette), [@golgoth85](https://github.com/golgoth85), [@tarasifua](https://github.com/tarasifua), [@Jaylouisw](https://github.com/Jaylouisw), [@wai-lau](https://github.com/wai-lau), [@TechnicaVivunt](https://github.com/TechnicaVivunt), [@bakman2](https://github.com/bakman2), [@elminpl](https://github.com/elminpl) and [@almostepic89](https://github.com/almostepic89), and MJ-83, for the fixes and reports.

## [1.3.29] - 2026-12-07
### Added
- Storage groups spread new titles over Library folders on several drives. ([#1535](https://github.com/HolyArrs/HolyArrs/issues/1535)) [@grtn91]
- A Storage page shows what fills the data folder, with limits. ([#1262](https://github.com/HolyArrs/HolyArrs/issues/1262)) [@JulianAtkins]
- Discreet sign-in hides the logo, artwork and remembered accounts. ([#1570](https://github.com/HolyArrs/HolyArrs/issues/1570)) [@SeerKan]
- A plugin you choose can advise which release to grab. ([#1566](https://github.com/HolyArrs/HolyArrs/issues/1566)) [@mrijke]
- Files deleted from disk can now be looked for again. ([#1609](https://github.com/HolyArrs/HolyArrs/issues/1609)) [@aritmp]
- Shows that only TheTVDB or TVmaze lists can be added. ([#1487](https://github.com/HolyArrs/HolyArrs/issues/1487)) [@coffbr01]
- arr API can delete one episode or movie file. ([#1601](https://github.com/HolyArrs/HolyArrs/issues/1601)) [@wlatic]
### Fixed
- Recyclarr can sync formats and profiles through the arr API. ([#1563](https://github.com/HolyArrs/HolyArrs/issues/1563)) [@ahatzz11]
- arr API answers the Lidarr calls Homepage and others use. ([#1545](https://github.com/HolyArrs/HolyArrs/issues/1545)) [@laurie71]
- Sources and Downloaders turn green soon after a late start. ([#711](https://github.com/HolyArrs/HolyArrs/issues/711)) [@JulianAtkins]
- A read-only download row says why it has no Pause. ([#1376](https://github.com/HolyArrs/HolyArrs/issues/1376)) [@JulianAtkins]
- A hand pick into a Look only folder says why at once. ([#1556](https://github.com/HolyArrs/HolyArrs/issues/1556)) [MJ-83, @andrewdunndev]
- A release whose grab gave up no longer shows Sent. ([#1581](https://github.com/HolyArrs/HolyArrs/issues/1581)) [@andrewdunndev]
- Adopted files follow your saved Keep up to date default. ([#1582](https://github.com/HolyArrs/HolyArrs/issues/1582)) [@andrewdunndev]
- Files named without audio are scored with what's inside. ([#1576](https://github.com/HolyArrs/HolyArrs/issues/1576)) [@andrewdunndev]
- Searching an episode whose file is gone works again. ([#1607](https://github.com/HolyArrs/HolyArrs/issues/1607)) [@aritmp, @Jaylouisw]
- Searches always include the original title. ([#1635](https://github.com/HolyArrs/HolyArrs/issues/1635)) [@redragor]
- Jellyfin refreshes only what changed after an import. ([#1600](https://github.com/HolyArrs/HolyArrs/issues/1600)) [@wlatic]
- A wrong OpenSubtitles.com login is now reported as one. ([#1586](https://github.com/HolyArrs/HolyArrs/issues/1586)) [@riquecouto]
- rdt-client files in a same-named folder import again. ([#1544](https://github.com/HolyArrs/HolyArrs/issues/1544)) [@pju51]
- Automatic downloads show who requested them. ([#1546](https://github.com/HolyArrs/HolyArrs/issues/1546)) [@fizzlepoof]
- SABnzbd's own reason shows when it refuses an NZB. ([#932](https://github.com/HolyArrs/HolyArrs/issues/932)) [@neno20st]
- The red bell count only shows when something needs fixing. ([#1536](https://github.com/HolyArrs/HolyArrs/issues/1536)) [@badgumby]
- Artists and albums get pictures with Your own keys. ([#1489](https://github.com/HolyArrs/HolyArrs/issues/1489)) [@coffbr01]
- TheTVDB shows get their posters. ([#1488](https://github.com/HolyArrs/HolyArrs/issues/1488)) [@coffbr01]
- Lidarr import no longer adds the same artist twice. ([#1552](https://github.com/HolyArrs/HolyArrs/issues/1552)) [@numbleski]
- A 4K Radarr's copies import from its own folder. ([#1257](https://github.com/HolyArrs/HolyArrs/issues/1257)) [huuva]
- A season with missing episodes is asked for again. ([#1642](https://github.com/HolyArrs/HolyArrs/issues/1642)) [Ion, @Jaylouisw]
- Single sign-on's callback follows your new domain. ([#1641](https://github.com/HolyArrs/HolyArrs/issues/1641)) [mt, @Jaylouisw]
- Single sign-on logs why a sign-in failed. ([#1047](https://github.com/HolyArrs/HolyArrs/issues/1047)) [@MeikelLP]
- Calendar's Today works when nothing is coming up. ([#929](https://github.com/HolyArrs/HolyArrs/issues/929)) [@AdmiralJunkie]
- Cards in See all popups play their trailer on hover. ([#756](https://github.com/HolyArrs/HolyArrs/issues/756)) [tradithen]
### Changed
- Check releases moved into the More menu, with a list icon. ([#456](https://github.com/HolyArrs/HolyArrs/issues/456)) [@JulianAtkins]
- Removing a Version asks "Remove" and says files stay. ([#1630](https://github.com/HolyArrs/HolyArrs/issues/1630)) [MJ-83]
### Docs
- Setup steps for connecting Agregarr. ([#1507](https://github.com/HolyArrs/HolyArrs/issues/1507)) [wagalan]
- A short AGENTS.md for contributors using coding agents. ([#1588](https://github.com/HolyArrs/HolyArrs/issues/1588)) [@magnus919]
### Thanks
Thanks to [@aritmp](https://github.com/aritmp), [@andrewdunndev](https://github.com/andrewdunndev), [@mbartsch](https://github.com/mbartsch), [@wlatic](https://github.com/wlatic), [@JulianAtkins](https://github.com/JulianAtkins), [@coffbr01](https://github.com/coffbr01), [@Jaylouisw](https://github.com/Jaylouisw), [@grtn91](https://github.com/grtn91), [@SeerKan](https://github.com/SeerKan), [@mrijke](https://github.com/mrijke), [@magnus919](https://github.com/magnus919), [@ahatzz11](https://github.com/ahatzz11), [@laurie71](https://github.com/laurie71), [@redragor](https://github.com/redragor), [@riquecouto](https://github.com/riquecouto), [@pju51](https://github.com/pju51), [@fizzlepoof](https://github.com/fizzlepoof), [@neno20st](https://github.com/neno20st), [@badgumby](https://github.com/badgumby), [@numbleski](https://github.com/numbleski), [@MeikelLP](https://github.com/MeikelLP), [@AdmiralJunkie](https://github.com/AdmiralJunkie), MJ-83, huuva, Ion, mt, tradithen and wagalan for the fixes and reports.

New and updated community plugins since 1.3.28: Home Assistant Sync by [@philliml74](https://github.com/philliml74), Whisper Subtitles by [@mandopatriot](https://github.com/mandopatriot), Fidelity by [@atocqueville](https://github.com/atocqueville), Jemplex by [@jwiese997](https://github.com/jwiese997), and Soulseek and Internet Archive Music by [@mbartsch](https://github.com/mbartsch).

## [1.3.28] - 2026-12-05
### Added
- Silo can be added as a media server, as a preview. ([#1202](https://github.com/HolyArrs/HolyArrs/issues/1202)) [@grtn91]
- Sign in with Silo, and link people to their Silo accounts. ([#1202](https://github.com/HolyArrs/HolyArrs/issues/1202)) [@grtn91]
- Silo watched titles, owned libraries and an Open in Silo button. ([#1202](https://github.com/HolyArrs/HolyArrs/issues/1202)) [@grtn91]
- Silo leaves out plays by deleted accounts when it marks titles watched. ([#1202](https://github.com/HolyArrs/HolyArrs/issues/1202)) [jparker80]
- Import lets you pick which seasons of a show stay up to date. ([#1492](https://github.com/HolyArrs/HolyArrs/issues/1492)) [@aritmp]
- Import can keep upgrading the episodes you have and add new ones. ([#1509](https://github.com/HolyArrs/HolyArrs/issues/1509)) [@aritmp]
- AI apps can list your movies, shows, episodes, artists, albums and tracks. ([#1532](https://github.com/HolyArrs/HolyArrs/issues/1532)) [@mbartsch]
- AI apps can open trailers by TMDB id. ([#1290](https://github.com/HolyArrs/HolyArrs/issues/1290)) [@MayankTahil]
- AI apps can list stuck imports and decide them. ([#1291](https://github.com/HolyArrs/HolyArrs/issues/1291)) [@MayankTahil]
- Plugin home widgets can link to websites you approve. ([#1292](https://github.com/HolyArrs/HolyArrs/issues/1292)) [@MayankTahil]
- Library stats: Check now re-reads just the files you picked. ([#1480](https://github.com/HolyArrs/HolyArrs/issues/1480)) [@mbartsch]
- Users: 4K choices grey out until Request 4K is on. ([#1511](https://github.com/HolyArrs/HolyArrs/issues/1511)) [@NotCavnfox]

### Fixed
- Search finds shows again when TVDB is the default and no TVDB key is set. ([#989](https://github.com/HolyArrs/HolyArrs/issues/989)) [@JulianAtkins]
- Hand searches list releases your Source did not tag with the id. ([#715](https://github.com/HolyArrs/HolyArrs/issues/715)) [@JulianAtkins]
- Genres pages show results when TV shows are off. ([#713](https://github.com/HolyArrs/HolyArrs/issues/713)) [@JulianAtkins]
- Covers show the whole poster when there is no wide picture. ([#1174](https://github.com/HolyArrs/HolyArrs/issues/1174)) [@JulianAtkins]
- Follows and their notices keep working with Requests off. ([#1454](https://github.com/HolyArrs/HolyArrs/issues/1454)) [@flaggz]
- A one-short-word show like You is found by name. ([#1500](https://github.com/HolyArrs/HolyArrs/issues/1500)) [u/Striking-Regular-725]
- A movie folder moves with its extras on upgrade, and says why when it stays. ([#1502](https://github.com/HolyArrs/HolyArrs/issues/1502)) [chesh]
- Letter folders and sort titles follow the naming language. ([#1483](https://github.com/HolyArrs/HolyArrs/issues/1483)) [@Yakouaho]
- Plugin pages fill the window under the top bar. ([#1452](https://github.com/HolyArrs/HolyArrs/issues/1452)) [@atocqueville]
- A plugin's page opens from its card in Plugins, with no reload. ([#1453](https://github.com/HolyArrs/HolyArrs/issues/1453)) [@atocqueville]
- Choose it anyway on an album replaces tracks with a copy as good. ([#1529](https://github.com/HolyArrs/HolyArrs/issues/1529)) [@mbartsch]
- A Version's choices reach episodes listed later. ([#1493](https://github.com/HolyArrs/HolyArrs/issues/1493)) [@aritmp]
- Adopting a show with episode names in another language links every season. ([#1490](https://github.com/HolyArrs/HolyArrs/issues/1490)) [@aritmp]
- Automatic searches skip an episode a leftover file already names. ([#1491](https://github.com/HolyArrs/HolyArrs/issues/1491)) [@aritmp]
- Naming keeps the edition where your pattern puts it. ([#1504](https://github.com/HolyArrs/HolyArrs/pull/1504)) [@NotCavnfox]
- Downloads hides Remove on rows of a read-only Downloader. ([#1497](https://github.com/HolyArrs/HolyArrs/pull/1497)) [@NotCavnfox]

### Security
- The tool that publishes releases uses a fixed WebSocket library (GHSA-37g9-w4hg-h9qr). HolyArrs itself was not affected. ([#1525](https://github.com/HolyArrs/HolyArrs/pull/1525)) [@CoderLuii]

### Thanks
Thanks to [@JulianAtkins](https://github.com/JulianAtkins), [@atocqueville](https://github.com/atocqueville), [@aritmp](https://github.com/aritmp), [@NotCavnfox](https://github.com/NotCavnfox), [@mbartsch](https://github.com/mbartsch), [@grtn91](https://github.com/grtn91), [@MayankTahil](https://github.com/MayankTahil), [@Yakouaho](https://github.com/Yakouaho), [@flaggz](https://github.com/flaggz), chesh, jparker80 and u/Striking-Regular-725 for the fixes and reports.

## [1.3.27] - 2026-12-04
### Added
- Library stats lists the files behind every count, with sizes and links to each title. ([#1478](https://github.com/HolyArrs/HolyArrs/issues/1478))
- Subtitles: undo a Sync fix, and plugin subtitle jobs can be capped and paused. ([#1484](https://github.com/HolyArrs/HolyArrs/pull/1484))

### Fixed
- A plugin that stopped on its own can be started again, and Logs shows why it stopped. ([#1473](https://github.com/HolyArrs/HolyArrs/issues/1473))
- Choose a release filters by source across every page, for albums and episodes too. ([#1476](https://github.com/HolyArrs/HolyArrs/issues/1476))
- Downloads from streaming mounts import again; HOLYARRS_LINK_TARGETS trusts the folders links point into. ([#1471](https://github.com/HolyArrs/HolyArrs/issues/1471))
- A video with an embedded cover no longer shows as unreadable. ([#1467](https://github.com/HolyArrs/HolyArrs/issues/1467))
- Mono audio shows in file names, and the bracket around it stays closed. ([#1455](https://github.com/HolyArrs/HolyArrs/issues/1455))
- Import keeps both HDR kinds from the release name, like [DV HDR10Plus]. ([#1451](https://github.com/HolyArrs/HolyArrs/issues/1451))

### Plugins
- Whisper Subtitles 1.2.0, Jemplex 1.6.1 and Soulseek (slskd) 0.2.3 are in the plugin list.

### Thanks
Thanks to @mbartsch, @maaximal, @NotCavnfox, @mandopatriot, @KasperHonore and @jwiese997 for the fixes, plugins and reports.

## [1.3.26] - 2026-12-04
### Fixed
- Import from Bazarr says why OpenSubtitles.com and other sites that need an account stay behind. ([#1457](https://github.com/HolyArrs/HolyArrs/issues/1457))
- Import from Sonarr brings each show's series type and its new-seasons choice over. ([#1456](https://github.com/HolyArrs/HolyArrs/issues/1456))
- Anime movies whose release names start with a [Group] tag are matched. ([#1461](https://github.com/HolyArrs/HolyArrs/issues/1461))
- Subtitle batches leave out files a search would skip. ([#1463](https://github.com/HolyArrs/HolyArrs/issues/1463))
- Downloads: Held files sits next to the speeds on wide screens and shows on an empty Downloads page. ([#1465](https://github.com/HolyArrs/HolyArrs/issues/1465))

### Thanks
Thanks to @baptiste-gislot and @Sekaiji for the fixes and the reports.

## [1.3.25] - 2026-12-04
### Fixed
- Library title pages open from the stored record while the metadata server is down, and fill in again without a reload. ([#1319](https://github.com/HolyArrs/HolyArrs/issues/1319))
- The episode list updates after matching leftover files, undoing, renaming or moving a folder, without reloading the page. ([#1323](https://github.com/HolyArrs/HolyArrs/issues/1323))
- Recently deleted: the badge counts only files still held, not ones already deleted with Delete now. ([#1348](https://github.com/HolyArrs/HolyArrs/issues/1348))
- Title page: the Keep switch sits under the banner. ([#1349](https://github.com/HolyArrs/HolyArrs/issues/1349))
- Sign-in keeps the session behind a proxy that always says https (such as Apache at /holyarrs), explains a dropped cookie, and the docs gain an Apache example. ([#1350](https://github.com/HolyArrs/HolyArrs/issues/1350))
- A Library scan looks inside letter folders (A, B, ...) instead of matching them as movies. ([#1351](https://github.com/HolyArrs/HolyArrs/issues/1351))

### Thanks
Thanks to almostepic89, purewasabi, auskento and huuva on the forum for the reports.

## [1.3.24] - 2026-12-04
### Changed
- Pick rules: Preferred protocol first now wins over points, keeps its pick when a file arrives, and stops a second download of the same file on the other protocol. ([#1318](https://github.com/HolyArrs/HolyArrs/issues/1318))

### Fixed
- Importing a large Lidarr library no longer fails as too big, and an answer Lidarr cuts off now stops the import instead of skipping every album. ([#188](https://github.com/HolyArrs/HolyArrs/issues/188))
- A Sonarr or Lidarr database over 1 GB can be imported, and a full temp folder gives a plain message. ([#1352](https://github.com/HolyArrs/HolyArrs/issues/1352))
- The first click on Import starts the import, even right after you change a folder. ([#1353](https://github.com/HolyArrs/HolyArrs/issues/1353))
- Lidarr import: one missing album or pressing no longer drops the artist's other choices, and the skipped ones are named. ([#1354](https://github.com/HolyArrs/HolyArrs/issues/1354))
- Sonarr import: shows outside Sonarr's root folders come over in the Library folder that holds their parent folder. ([#1355](https://github.com/HolyArrs/HolyArrs/issues/1355))
- A language word in a movie title, like "The Italian Job", no longer cuts the title and year. ([#1313](https://github.com/HolyArrs/HolyArrs/issues/1313))
- Subtitles: built-in tracks of linked videos are read, and you can translate from them. ([#1429](https://github.com/HolyArrs/HolyArrs/issues/1429))
- Plugins: one that only adds pages no longer says it can open HolyArrs to the internet, and Install opens the details first. ([#1425](https://github.com/HolyArrs/HolyArrs/issues/1425))

### Thanks
Thanks to @NotCavnfox for three fixes, to AlmostEpic89, steprog, GreyJoshy94, Sekaiji and misterdohl for the reports, and to numbleski and u/flippage on the forum and Reddit.

## [1.3.23] - 2026-12-04
### Added
- Find better music copies from an artist's page and from Library > Music. ([#1405](https://github.com/HolyArrs/HolyArrs/issues/1405))
- Calendar can hide shows you stopped keeping up to date. ([#1088](https://github.com/HolyArrs/HolyArrs/issues/1088))
- Telegram alerts can post to a topic. ([#1035](https://github.com/HolyArrs/HolyArrs/issues/1035))
- Subtitle sync keeps breaks in a video in step. ([#1420](https://github.com/HolyArrs/HolyArrs/pull/1420))
### Fixed
- Search shows movies, shows and people like Explore, with whole covers. ([#1174](https://github.com/HolyArrs/HolyArrs/issues/1174))
- A release picked by hand goes to the Version that still wants a copy. ([#1241](https://github.com/HolyArrs/HolyArrs/issues/1241))
- Tagged .m4a files are matched after a rescan. ([#1316](https://github.com/HolyArrs/HolyArrs/issues/1316))
- Scheduled jobs that run long are named in the log. ([#917](https://github.com/HolyArrs/HolyArrs/issues/917))
- Explore shows titles you own as in your library. ([#1396](https://github.com/HolyArrs/HolyArrs/issues/1396))
- Approved asks no longer spin on Processing forever. ([#1398](https://github.com/HolyArrs/HolyArrs/issues/1398))
- A track with two copies in one download is no longer left out. ([#1401](https://github.com/HolyArrs/HolyArrs/issues/1401))
- A stale answer from the metadata server no longer fails a search. ([#1402](https://github.com/HolyArrs/HolyArrs/issues/1402))
- Downloads shows an album's folder as its path. ([#1403](https://github.com/HolyArrs/HolyArrs/issues/1403))
- The image keeps /tmp writable whatever the build tools. ([#1404](https://github.com/HolyArrs/HolyArrs/issues/1404))
- qBittorrent sends are looked up again after an error, never sent twice. ([#1177](https://github.com/HolyArrs/HolyArrs/issues/1177))
### Changed
- Single sign-on takes your join name from your email first. ([#1343](https://github.com/HolyArrs/HolyArrs/issues/1343))
### Security
- Imports check every file path stays inside your library folders.

### Thanks
Thanks to @mbartsch, @NotCavnfox, @alexneo2003 and @mandopatriot for the code, and to @JulianAtkins, @IonBazan, @miket0813, @albertojimenezgil, @samAnnisBrown, @LegendaryDrogan, @jordanhinks and @Sekaiji for the reports.

## [1.3.22] - 2026-12-03
### Fixed
- Library episode lists and History show episode and show names in your language. ([#1251](https://github.com/HolyArrs/HolyArrs/issues/1251))
- Renaming uses localized episode and movie titles, and German-original titles keep their German name. ([#1308](https://github.com/HolyArrs/HolyArrs/issues/1308))
- Renaming uses localized movie titles when you choose a name language. ([#1357](https://github.com/HolyArrs/HolyArrs/issues/1357))
- Settings > Library folders wraps its text properly in long languages like Russian. ([#1298](https://github.com/HolyArrs/HolyArrs/issues/1298))
- Trakt sign-in no longer asks for a client secret that new Trakt apps do not have. ([#1259](https://github.com/HolyArrs/HolyArrs/issues/1259))
- A refused Trakt VIP read no longer signs you out of Trakt. ([#1258](https://github.com/HolyArrs/HolyArrs/issues/1258))
- Finish setup no longer jumps back home after opening the wizard. ([#1345](https://github.com/HolyArrs/HolyArrs/issues/1345))
- Home no longer shows a far too high speed while NZBGet unpacks. ([#1204](https://github.com/HolyArrs/HolyArrs/issues/1204))
- Plugins start again after an update, even when the saved blocklist was signed with an old key. ([#1205](https://github.com/HolyArrs/HolyArrs/issues/1205))
- Sources sent from Prowlarr arrive switched on. Ones added earlier: press Resume once. ([#1107](https://github.com/HolyArrs/HolyArrs/issues/1107))
- The movie folder pattern accepts file words. ([#1254](https://github.com/HolyArrs/HolyArrs/issues/1254))
- An episode whose name ends in an ellipsis is no longer left over. ([#1255](https://github.com/HolyArrs/HolyArrs/issues/1255))
- A remux release is read as a remux, and a refused import cleans up after itself. ([#1031](https://github.com/HolyArrs/HolyArrs/issues/1031))
- Plugins show one Signed chip, and search is usable on phones. ([#1021](https://github.com/HolyArrs/HolyArrs/issues/1021))

### Thanks
Thanks to @redzacmx3, @revog, @OleksiyPenkov, @tyleratk, @Burner3212 and @mandopatriot for the reports, and to almostepic89, roychassi, userusernamename, chesh and purewasabi on the forum.

## [1.3.21] - 2026-12-03
### Fixed
- Import accepts grabs with umlauts, a German subtitle or a year one off. ([#1175](https://github.com/HolyArrs/HolyArrs/issues/1175))
- A new folder pattern now applies to titles already in the Library. ([#1178](https://github.com/HolyArrs/HolyArrs/issues/1178))
- Followed links are counted, Review accepts them and import by hand reads their size. ([#1182](https://github.com/HolyArrs/HolyArrs/issues/1182))
- Rescan updates the quality of a file swapped in place before 1.3.11. ([#1184](https://github.com/HolyArrs/HolyArrs/issues/1184))
- A show the details source no longer finds keeps its fetch time. ([#1187](https://github.com/HolyArrs/HolyArrs/issues/1187))
- The red dot on your own Metadata keys clears. ([#1192](https://github.com/HolyArrs/HolyArrs/issues/1192))
- The Source test reports the real error when a Newznab Source answers 429. ([#1201](https://github.com/HolyArrs/HolyArrs/issues/1201))
- With your own keys, new albums show up and artists get a fresh music package. ([#1218](https://github.com/HolyArrs/HolyArrs/issues/1218))
- German "Subbed" and "OmU" releases are no longer read as German audio. ([#1242](https://github.com/HolyArrs/HolyArrs/issues/1242))
- A double-episode release picked by hand for one episode imports. ([#1247](https://github.com/HolyArrs/HolyArrs/issues/1247))
- Single sign-on keeps your issuer exactly as typed, so Authelia works. ([#1260](https://github.com/HolyArrs/HolyArrs/issues/1260))
- The Library sort order is kept and saves with a custom filter. ([#1294](https://github.com/HolyArrs/HolyArrs/issues/1294))
- Review no longer holds a release when the wanted language is on another audio track. ([#1314](https://github.com/HolyArrs/HolyArrs/issues/1314))
- "Search when added" still runs if the metadata refresh fails. ([#1315](https://github.com/HolyArrs/HolyArrs/issues/1315))
- Search by ID also tries wanted-language names. ([#1327](https://github.com/HolyArrs/HolyArrs/issues/1327))

### Plugins
- Whisper Subtitles 1.0.1, Fidelity 1.0.0, Jemplex 1.6.0, Discord 1.1.0 and Soulseek (slskd) 0.2.2 are in the plugin list. Soulseek needs 1.3.17 or newer.

### Thanks
Thanks to @AlbertFlindt, @Sekaiji, @ArBohe, @badgumby, @ahatzz11, @mrjano, @redzacmx3, @s17t, @kabatp and @Patonon for the reports, and to @mandopatriot (Whisper Subtitles), @atocqueville (Fidelity), @jwiese997 (Jemplex), @NotCavnfox (Discord) and @mbartsch (Soulseek) for their plugins.

## [1.3.20] - 2026-12-03
### Security fixes
- Sign-in: the "skip local login" setting no longer trusts the Docker bridge gateway on its own. (GHSA-g93v-885m-26cr)
- An API key can no longer set up or turn on two-factor sign-in. (GHSA-jrcp-34mp-h878)
- AI apps now wait for your OK on the Approve page before actions run, including plugin tools that change things. (GHSA-q9fp-4hmv-gcv7)
- Downloads and imports check where a link points before following it. (GHSA-pvv8-4fhc-7p2p, GHSA-x98g-gcc2-6xfq, GHSA-9wpw-4xvw-fpww)
- Files added to a downloader by hand follow the same tracker filter. (GHSA-4v3r-3g24-qg37)
- Extra path checks when reading imports, tag files and the plugin manifest cache.
- Also fixed in 1.3.19: GHSA-4wvj-6j5f-pxqv, GHSA-5g2f-xq98-wmqm, GHSA-xrhm-798p-7rgm.
### Changed
- Contributor docs: the pull request template and CONTRIBUTING.md now say the same thing about issues first.

### Thanks
Thanks to @lml20000827, @get-fooby, @Sekaiji and @NurstarK for reporting security issues privately, and @wai-lau for the contributor-docs catch.

## [1.3.19] - 2026-12-03
### Added
- Keep, delete or add single albums from the Library, on phones too. ([#1335](https://github.com/HolyArrs/HolyArrs/issues/1335))
- Search the whole Better copy list at once, after you confirm. ([#1333](https://github.com/HolyArrs/HolyArrs/issues/1333))
- Add or remove tags on the titles you select. ([#1185](https://github.com/HolyArrs/HolyArrs/issues/1185))
- Add a show with only its pilot. ([#1060](https://github.com/HolyArrs/HolyArrs/issues/1060))
- A title in a second Library folder comes in as another Version. ([#1257](https://github.com/HolyArrs/HolyArrs/issues/1257))
- A show in a 1080p and a 4K Sonarr comes over as one title. ([#492](https://github.com/HolyArrs/HolyArrs/issues/492))
- Formats with up to 250 tests come over from Sonarr and Radarr. ([#1299](https://github.com/HolyArrs/HolyArrs/issues/1299))
- Use your own TMDB key while the metadata server is down. ([#1268](https://github.com/HolyArrs/HolyArrs/issues/1268))
- Used and expired invite links can be removed. ([#1061](https://github.com/HolyArrs/HolyArrs/issues/1061))
- Trusted proxy sign-in makes one account per Jellyfin user. ([#1286](https://github.com/HolyArrs/HolyArrs/issues/1286))
- Shows whose release names a season by its name are found. ([#1283](https://github.com/HolyArrs/HolyArrs/issues/1283))
- Album searches send the year, and retry without it. ([#1332](https://github.com/HolyArrs/HolyArrs/issues/1332))
- qBittorrent with no sign-in can be added. ([#1302](https://github.com/HolyArrs/HolyArrs/issues/1302))
- A plugin widget row can show a figure like the Home tiles. ([#1295](https://github.com/HolyArrs/HolyArrs/issues/1295))
### Fixed
- A removal the downloader refuses stops retrying and asks you. ([#1245](https://github.com/HolyArrs/HolyArrs/issues/1245))
- Shows with a romaji name are searched by their English name first. ([#1284](https://github.com/HolyArrs/HolyArrs/issues/1284))
- A year at the end of a name in brackets or after a dash is read as the year. ([#1279](https://github.com/HolyArrs/HolyArrs/issues/1279))
- DVDip is read as a DVD source. ([#1281](https://github.com/HolyArrs/HolyArrs/issues/1281))
- Episode versions like S01E01v2 are read. ([#1311](https://github.com/HolyArrs/HolyArrs/issues/1311))
- JAP in a release name means Japanese audio. ([#1181](https://github.com/HolyArrs/HolyArrs/issues/1181))
- A file's own release is never offered as a better copy. ([#1188](https://github.com/HolyArrs/HolyArrs/issues/1188))
- Choose a release no longer flashes while a search runs. ([#1198](https://github.com/HolyArrs/HolyArrs/issues/1198))
- The title page logo no longer blinks on a live update. ([#1234](https://github.com/HolyArrs/HolyArrs/issues/1234))
- Plugins reading downloads and requests get every row. ([#1126](https://github.com/HolyArrs/HolyArrs/issues/1126))
- Choosing an album edition removes the extra audio files. ([#1196](https://github.com/HolyArrs/HolyArrs/issues/1196))
- A hidden track 0 is kept in album editions. ([#1331](https://github.com/HolyArrs/HolyArrs/issues/1331))
- Waiting-for-files rows keep their status and show Review only when ready. ([#1330](https://github.com/HolyArrs/HolyArrs/issues/1330))
- YTS results get their .torrent file link. ([#1334](https://github.com/HolyArrs/HolyArrs/issues/1334))
- Pasted keys and IDs lose stray spaces; passwords stay as typed. ([#1328](https://github.com/HolyArrs/HolyArrs/issues/1328))
### Changed
- Normal releases are preferred over Audio Description, unless you want its language. ([#1063](https://github.com/HolyArrs/HolyArrs/issues/1063))
- Server names with accents or other non-Latin letters must be typed in their xn-- form.
- Downloaders get links that HolyArrs fetched first when the Source is on your own network.
### Docs
- Sonarr and Radarr formats come over as traits, with every reason one is left out. ([#1303](https://github.com/HolyArrs/HolyArrs/issues/1303))
### Security
- Tightened how HolyArrs checks server names, plugin connections and download links. Thanks to Nurstar (Aeon.fun) for the reports.

### Thanks
Thanks to [@johnschult](https://github.com/HolyArrs/HolyArrs/issues/1268) for #1268, [@NotCavnfox](https://github.com/NotCavnfox) for #1245, #1061, #1257, #492, #1181, #1126, #1188 and #1198, [@wai-lau](https://github.com/wai-lau) for #1286, #1283, #1284, #1279, #1281 and #1311, [@mbartsch](https://github.com/mbartsch) for #1335, #1333, #1060, #1332, #1196, #1331, #1330, #1334 and #1063, [@alexneo2003](https://github.com/HolyArrs/HolyArrs/issues/1185) for #1185, [@AdmiralJunkie](https://github.com/HolyArrs/HolyArrs/issues/1234) for #1234, caltain on the [forum](https://community.holyarrs.com/t/433) for #1126, [@baptiste-gislot](https://github.com/baptiste-gislot) for #1299, #1302, #1303 and #1328, [@andrewdunndev](https://github.com/HolyArrs/HolyArrs/issues/1328) for #1328, [@futureaeons](https://github.com/HolyArrs/HolyArrs/issues/1295) for #1295, and Nurstar (Aeon.fun) for the security reports. New plugins: Fidelity 1.0.0 by [@atocqueville](https://github.com/atocqueville) and Whisper Subtitles 1.0.1 by [@mandopatriot](https://github.com/mandopatriot).

## [1.3.18] - 2026-12-01
### Added
- Library clean-up rules with a preview, a Leaving soon list and a Keep mark. ([#604](https://github.com/HolyArrs/HolyArrs/issues/604))
- Keep more than one edition of the same album. ([#737](https://github.com/HolyArrs/HolyArrs/issues/737))
- Plugins can learn the file linked to each track and episode. ([#1071](https://github.com/HolyArrs/HolyArrs/issues/1071))
- Plugins can check a finished download before it is imported. ([#995](https://github.com/HolyArrs/HolyArrs/issues/995))
- A plugin's button can link an outside account in one click from My account. ([#828](https://github.com/HolyArrs/HolyArrs/issues/828))
- The Add an app sheet can read an old app from a backup file. ([#674](https://github.com/HolyArrs/HolyArrs/issues/674))

### Thanks
Thanks to [@diblaze](https://github.com/HolyArrs/HolyArrs/issues/674) for #674, [@NotCavnfox](https://github.com/HolyArrs/HolyArrs/issues/828) for #828 and futureaeons on the [forum](https://community.holyarrs.com/t/419) for #1071.

## [1.3.17] - 2026-12-01
### Added
- Pick a different folder for each person's requests. ([#983](https://github.com/HolyArrs/HolyArrs/issues/983))
- Requested titles land on the person's Plex watchlist. ([#774](https://github.com/HolyArrs/HolyArrs/issues/774))
- Subtitle cleanup catches ads mid-file and cleans other apps' subtitles. ([#825](https://github.com/HolyArrs/HolyArrs/issues/825))
- Added qualities can have their own folders and their own copy. ([#700](https://github.com/HolyArrs/HolyArrs/issues/700))
- Members see a plainer account page and only their own media server. ([#694](https://github.com/HolyArrs/HolyArrs/issues/694))
- Setup reads the Sonarr and Radarr variable names. ([#1115](https://github.com/HolyArrs/HolyArrs/issues/1115))
- New titles get their Plex label a minute after arriving. ([#759](https://github.com/HolyArrs/HolyArrs/issues/759))
- The Explore hover preview shows genres. ([#847](https://github.com/HolyArrs/HolyArrs/issues/847))
- Every plugin can be allowed to reach your own servers. ([#1272](https://github.com/HolyArrs/HolyArrs/issues/1272))

## [1.3.16] - 2026-12-01
### Added
- Each Source can set its own seed goal, filled from Prowlarr. ([#948](https://github.com/HolyArrs/HolyArrs/issues/948))
- Choose a release shows each torrent's file count and file list. ([#958](https://github.com/HolyArrs/HolyArrs/issues/958))
- Recently deleted has a Delete now button. ([#693](https://github.com/HolyArrs/HolyArrs/issues/693))
- Rename files also renames the movie folder, and so does an upgrade. ([#775](https://github.com/HolyArrs/HolyArrs/issues/775))
- A File missing filter and a relink for renamed folders. ([#1073](https://github.com/HolyArrs/HolyArrs/issues/1073))
- Import lists unsure matches from the surest down. ([#1074](https://github.com/HolyArrs/HolyArrs/issues/1074))
- The {release_torrent} naming word uses the torrent's own name. ([#1069](https://github.com/HolyArrs/HolyArrs/issues/1069))
- Pick rules can skip releases packed in RAR, ZIP or 7z. ([#959](https://github.com/HolyArrs/HolyArrs/issues/959))
- A replaced download moves to the category you choose in qBittorrent. ([#1068](https://github.com/HolyArrs/HolyArrs/issues/1068))
- Search other words when you choose a release by hand. ([#795](https://github.com/HolyArrs/HolyArrs/issues/795))
- Apply the music defaults to artists already in the Library. ([#738](https://github.com/HolyArrs/HolyArrs/issues/738))
- A Log level setting adds more detail to the event log. ([#991](https://github.com/HolyArrs/HolyArrs/issues/991))

## [1.3.15] - 2026-12-01
### Added
- Rename the movies you tick from one dialog. ([#1132](https://github.com/HolyArrs/HolyArrs/issues/1132))
- A Reduce motion switch turns animations down. ([#727](https://github.com/HolyArrs/HolyArrs/issues/727))
- Language packs from older versions still translate. ([#1125](https://github.com/HolyArrs/HolyArrs/issues/1125))
- Allow a title on the Never-add list again from its page. ([#791](https://github.com/HolyArrs/HolyArrs/issues/791))
- Settings: the trailer autoplay hint names every place trailers play. ([#778](https://github.com/HolyArrs/HolyArrs/issues/778))
- Plugins stop with a warning; the log says when limits are off. ([#1072](https://github.com/HolyArrs/HolyArrs/issues/1072))
- The Unraid template starts with one shared /data folder. ([#776](https://github.com/HolyArrs/HolyArrs/issues/776))
- Followed shows not yet in the Library show on the Calendar. ([#1106](https://github.com/HolyArrs/HolyArrs/issues/1106))
- Check releases works on shows too. ([#934](https://github.com/HolyArrs/HolyArrs/issues/934))
- Plugins has a Refresh button that checks for new plugins right away.
### Fixed
- Moving a title moves its whole folder, rescan-found files too. ([#1079](https://github.com/HolyArrs/HolyArrs/issues/1079))
- Rescanning one title marks its deleted files missing. ([#705](https://github.com/HolyArrs/HolyArrs/issues/705))
- Single sign-on says why the provider could not be reached. ([#1047](https://github.com/HolyArrs/HolyArrs/issues/1047))
- Hands-off mode no longer asks for a Library folder. ([#710](https://github.com/HolyArrs/HolyArrs/issues/710))
- Choosing an episode order rescans the show's folder. ([#1082](https://github.com/HolyArrs/HolyArrs/issues/1082))
- Movie folder patterns refuse words only a file can fill. ([#1077](https://github.com/HolyArrs/HolyArrs/issues/1077))
- Pages change without the fade in Firefox. ([#818](https://github.com/HolyArrs/HolyArrs/issues/818))
### Docs
- Keep a 3D copy of a movie as a second Version. ([#751](https://github.com/HolyArrs/HolyArrs/issues/751))

## [1.3.14] - 2026-12-01
### Added
- Searching with a year or an id finds the right title. ([#989](https://github.com/HolyArrs/HolyArrs/issues/989))
- Check releases keeps every torrent, even ones sharing a name. ([#715](https://github.com/HolyArrs/HolyArrs/issues/715))
- Sources and Downloaders turn green on their own after a slow start. ([#711](https://github.com/HolyArrs/HolyArrs/issues/711))
- Pick rules can want every language HolyArrs reads, not just 26. ([#760](https://github.com/HolyArrs/HolyArrs/issues/760))
### Fixed
- Changing Pick rules keeps Check releases open. ([#714](https://github.com/HolyArrs/HolyArrs/issues/714))
- An NZB a Source sends is checked before SABnzbd gets it. ([#932](https://github.com/HolyArrs/HolyArrs/issues/932))
- A plain website address points you to Prowlarr or Jackett. ([#1040](https://github.com/HolyArrs/HolyArrs/issues/1040))
- Cyrillic and other non-Latin show names are found on word-only Sources. ([#1066](https://github.com/HolyArrs/HolyArrs/issues/1066))
- Releases named with a translated title match their movie or show. ([#820](https://github.com/HolyArrs/HolyArrs/issues/820))
- Genre and category pages retry instead of showing empty. ([#713](https://github.com/HolyArrs/HolyArrs/issues/713))
- One title the metadata server refuses no longer stalls an import. ([#697](https://github.com/HolyArrs/HolyArrs/issues/697))
- One failed lookup no longer pauses every background lookup. ([#787](https://github.com/HolyArrs/HolyArrs/issues/787))
- Adding a show with TVMaze finds it. ([#811](https://github.com/HolyArrs/HolyArrs/issues/811))
- Add to library stays when shows use TheTVDB for details. ([#1075](https://github.com/HolyArrs/HolyArrs/issues/1075))
### Changed
- A Downloader that is down is logged once, not every minute. ([#807](https://github.com/HolyArrs/HolyArrs/issues/807))

## [1.3.13] - 2026-11-30
### Added
- Season packs on qBittorrent get a few episodes at a time again. ([#843](https://github.com/HolyArrs/HolyArrs/issues/843))
- Removing a Downloader closes its failed downloads. ([#1133](https://github.com/HolyArrs/HolyArrs/issues/1133))
- Albums follow the Pressing your files' tags name. ([#736](https://github.com/HolyArrs/HolyArrs/issues/736))
- Unmatched music files say why, naming their Pressing. ([#739](https://github.com/HolyArrs/HolyArrs/issues/739))
### Fixed
- Download progress shows the downloader's own number, no flipping. ([#985](https://github.com/HolyArrs/HolyArrs/issues/985))
- A refused show or album import removes its download. ([#1031](https://github.com/HolyArrs/HolyArrs/issues/1031))
- RuTracker music names with a [16/44] tag are read right. ([#1062](https://github.com/HolyArrs/HolyArrs/issues/1062))
- Scans and imports skip macOS ._ files. ([#1118](https://github.com/HolyArrs/HolyArrs/issues/1118))
- Movie folders named like "Matrix, The (1999)" match on import. ([#1043](https://github.com/HolyArrs/HolyArrs/issues/1043))

## [1.3.12] - 2026-11-30
### Added
- Pick which seasons to add when adding a show. ([#994](https://github.com/HolyArrs/HolyArrs/issues/994))
- Invites can make the new person's Jellyfin or Emby account. ([#502](https://github.com/HolyArrs/HolyArrs/issues/502))
- Titles you already have on Plex, Jellyfin or Emby show as owned. ([#1067](https://github.com/HolyArrs/HolyArrs/issues/1067))
- Write .plexmatch and NFO files so media servers match by id. ([#951](https://github.com/HolyArrs/HolyArrs/issues/951))
- Sources show their picks, last pick and last result. ([#743](https://github.com/HolyArrs/HolyArrs/issues/743))
- Asking for 4K is a permission the owner grants. ([#1102](https://github.com/HolyArrs/HolyArrs/issues/1102))
- Downloader paths can be network shares like `\\server\share`. ([#875](https://github.com/HolyArrs/HolyArrs/issues/875))
### Fixed
- Files with no HDR in the name get HDR from the file. ([#874](https://github.com/HolyArrs/HolyArrs/issues/874))
- Failed downloads can be removed, even once the downloader dropped them. ([#695](https://github.com/HolyArrs/HolyArrs/issues/695))
- Removing a download clears its Review rows. ([#1070](https://github.com/HolyArrs/HolyArrs/issues/1070))
- A refused torrent seeds before it is removed. ([#1031](https://github.com/HolyArrs/HolyArrs/issues/1031))
- Imports match a grabbed file with a glued or re-scripted name. ([#1083](https://github.com/HolyArrs/HolyArrs/issues/1083))
- Existing episode files link by episode name, not position. ([#1029](https://github.com/HolyArrs/HolyArrs/issues/1029))
- Movie imports read quality from the grabbed release. ([#770](https://github.com/HolyArrs/HolyArrs/issues/770))
- Explore's + lets members pick a quality. ([#1090](https://github.com/HolyArrs/HolyArrs/issues/1090))
- An adopted movie below good enough looks for a better copy. ([#1089](https://github.com/HolyArrs/HolyArrs/issues/1089))
- A bracketed site name in front is not the title. ([#1080](https://github.com/HolyArrs/HolyArrs/issues/1080))
- Tags and the group in one last bracket keep the source. ([#1095](https://github.com/HolyArrs/HolyArrs/issues/1095))
- Plugin pages scroll once and are not clipped at the corners. ([#1012](https://github.com/HolyArrs/HolyArrs/issues/1012))
- The tag box suggests tags in the app's own list. ([#1130](https://github.com/HolyArrs/HolyArrs/issues/1130))
- A music artist that can't be found is tried again later. ([#1096](https://github.com/HolyArrs/HolyArrs/issues/1096))

## [1.3.11] - 2026-11-29
### Added
- Plugins can add subtitle sites, even ones that write subtitles from the audio. ([#327](https://github.com/HolyArrs/HolyArrs/issues/327))
- Save a movie or episode file to your device. ([#784](https://github.com/HolyArrs/HolyArrs/issues/784))
- Pick the page HolyArrs opens on: Home, Explore, New & Popular or Library. ([#785](https://github.com/HolyArrs/HolyArrs/issues/785))
- Set tags on a title from its Library tab or when adding it. ([#1001](https://github.com/HolyArrs/HolyArrs/issues/1001))
- Want an episode in one Version only, like just the dub. ([#842](https://github.com/HolyArrs/HolyArrs/issues/842))
- qBittorrent can move imported torrents to one category or one per type. ([#1098](https://github.com/HolyArrs/HolyArrs/issues/1098))
### Fixed
- Releases rank by the seeder counts the trackers really see. ([#1059](https://github.com/HolyArrs/HolyArrs/issues/1059))
- Symlinked downloads import when links are followed. ([#754](https://github.com/HolyArrs/HolyArrs/issues/754))
- A file replaced in place is read again on rescan. ([#832](https://github.com/HolyArrs/HolyArrs/issues/832))
### Community plugins
- [Whisper Subtitles](https://github.com/mandopatriot/whisper-subtitles) by [@mandopatriot](https://github.com/mandopatriot)
- [Discord](https://github.com/NotCavnfox/holyarrs-discord) by [@NotCavnfox](https://github.com/NotCavnfox)

## [1.3.10] - 2026-11-29
### Added
- Link an album to its folder by hand, with a preview. ([#898](https://github.com/HolyArrs/HolyArrs/issues/898))
- Plugins pick their folders from your Library folders. ([#1030](https://github.com/HolyArrs/HolyArrs/issues/1030))
- Settings warns when tags leave titles with no Source to search. ([#1003](https://github.com/HolyArrs/HolyArrs/issues/1003))
### Fixed
- Stall times go under an hour; dead grabs no longer block them. ([#1058](https://github.com/HolyArrs/HolyArrs/issues/1058))
- Library shows titles in your language, like Explore. ([#1044](https://github.com/HolyArrs/HolyArrs/issues/1044))
- A refused movie download is cleared from its Downloader. ([#1053](https://github.com/HolyArrs/HolyArrs/pull/1053))
### Thanks
Thanks to [@Jaylouisw](https://github.com/HolyArrs/HolyArrs/pull/1019), [@wai-lau](https://github.com/HolyArrs/HolyArrs/pull/1057), [@NiftyMule](https://github.com/HolyArrs/HolyArrs/pull/1045), [@NotCavnfox](https://github.com/HolyArrs/HolyArrs/pull/1053), [@alexneo2003](https://github.com/HolyArrs/HolyArrs/pull/1004), [@wlatic](https://github.com/HolyArrs/HolyArrs/pull/879), [@ArBohe](https://github.com/HolyArrs/HolyArrs/issues/898), [@booooza](https://github.com/HolyArrs/HolyArrs/issues/1030) and [@Burner3212](https://github.com/HolyArrs/HolyArrs/issues/1031).

## [1.3.9] - 2026-11-29
### Fixed
- Album tracks named with "&" or a shorter title import again. ([#1049](https://github.com/HolyArrs/HolyArrs/issues/1049))
- Usenet albums are no longer refused for their file count. ([#1046](https://github.com/HolyArrs/HolyArrs/issues/1046))
- An album grab that waits in the queue keeps all its tracks. ([#1048](https://github.com/HolyArrs/HolyArrs/issues/1048))
- Sources work again through proxies like Gluetun. ([#718](https://github.com/HolyArrs/HolyArrs/issues/718))
- A failed metadata lookup no longer counts as refreshed. ([#1013](https://github.com/HolyArrs/HolyArrs/pull/1013))
- Plugins get their key when the owner allows running without the file lock. ([#746](https://github.com/HolyArrs/HolyArrs/issues/746))
- A file matched by hand shows its quality right away. ([#1038](https://github.com/HolyArrs/HolyArrs/issues/1038))

## [1.3.8] - 2026-11-29
### Added
- Needs a decision alerts open the download they are about. ([#939](https://github.com/HolyArrs/HolyArrs/issues/939))
### Fixed
- Imports that worked on a retry show as imported in History. ([#1064](https://github.com/HolyArrs/HolyArrs/issues/1064))
- Settings no longer stays blank after leaving My account. ([#1032](https://github.com/HolyArrs/HolyArrs/issues/1032))
- The bell count matches the pinned alerts in the list. ([#909](https://github.com/HolyArrs/HolyArrs/issues/909))
- Pinned alerts are no longer cut off at the bottom. ([#936](https://github.com/HolyArrs/HolyArrs/issues/936))
- Kodi picks up new shows and clears removed ones. ([#1024](https://github.com/HolyArrs/HolyArrs/issues/1024))
- Single-file torrents from rdt-client import again. ([#984](https://github.com/HolyArrs/HolyArrs/issues/984))

## [1.3.7] - 2026-11-29
### Added
- The owner picks what new people can do when they join. ([#691](https://github.com/HolyArrs/HolyArrs/issues/691))
- History shows why a search failed. ([#999](https://github.com/HolyArrs/HolyArrs/issues/999))
### Fixed
- Searching a title with its year, like "Strike 2017", finds it. ([#989](https://github.com/HolyArrs/HolyArrs/issues/989))
- Show files named by the show's letters, like "DBS", import again. ([#950](https://github.com/HolyArrs/HolyArrs/issues/950))
- Two Downloaders on one qBittorrent no longer share categories. ([#952](https://github.com/HolyArrs/HolyArrs/issues/952))
- IPTorrents added with a cookie shows sizes again. ([#930](https://github.com/HolyArrs/HolyArrs/pull/930))
- The Plugins Refresh button fetches the lists right away. ([#1006](https://github.com/HolyArrs/HolyArrs/pull/1006))
### Community plugins
- [Discord](https://github.com/NotCavnfox/holyarrs-discord) by [@NotCavnfox](https://github.com/NotCavnfox)

## [1.3.6] - 2026-11-27
### Fixed
- Plugin lists update again after the signing key change.
### Community plugins
- [Discord](https://github.com/NotCavnfox/holyarrs-discord) by [@NotCavnfox](https://github.com/NotCavnfox)
- [FlareSolverr](https://github.com/wozniakpawel/holyarrs-flaresolverr) by [@wozniakpawel](https://github.com/wozniakpawel)
- [Language Checker](https://github.com/roychassi/language-checker) by [@roychassi](https://github.com/roychassi)

## [1.3.5] - 2026-11-27
### Fixed
- A missing movie file no longer blocks its new file. ([#798](https://github.com/HolyArrs/HolyArrs/issues/798))
- Prowlarr music indexers now search for albums. ([#849](https://github.com/HolyArrs/HolyArrs/issues/849))
- Language packs install again on new versions. ([#767](https://github.com/HolyArrs/HolyArrs/issues/767))
- One rescan marks a moved file missing. ([#809](https://github.com/HolyArrs/HolyArrs/issues/809))
- Movies with no poster get one in the scheduled refresh. ([#810](https://github.com/HolyArrs/HolyArrs/issues/810))
- Long title pills clear the search bar; spacing fixes. ([#931](https://github.com/HolyArrs/HolyArrs/issues/931))
- Show imports read quality from the grabbed release. ([#770](https://github.com/HolyArrs/HolyArrs/issues/770))
- Imports trust the grab when a file shortens the show name. ([#950](https://github.com/HolyArrs/HolyArrs/issues/950))
- Staff can change a show's only Version. ([#796](https://github.com/HolyArrs/HolyArrs/issues/796))
- Show settings say Kept in part when some is kept. ([#927](https://github.com/HolyArrs/HolyArrs/issues/927))
- The empty season note fits on one line. ([#928](https://github.com/HolyArrs/HolyArrs/issues/928))
- Calendar jumps back to the current day again. ([#929](https://github.com/HolyArrs/HolyArrs/issues/929))
- Found music files match after an artist refresh. ([#735](https://github.com/HolyArrs/HolyArrs/issues/735))
- Album folders like "5_55 [FLAC 24-96]" match their album. ([#898](https://github.com/HolyArrs/HolyArrs/issues/898))
- Import by hand can pick the album's Pressing. ([#777](https://github.com/HolyArrs/HolyArrs/issues/777))
- Plugins get an API token without the file lock. ([#746](https://github.com/HolyArrs/HolyArrs/issues/746))
- Newly published plugins show when none are installed. ([#924](https://github.com/HolyArrs/HolyArrs/issues/924))
- An empty number setting turns Save off. ([#922](https://github.com/HolyArrs/HolyArrs/issues/922))
- Developer plugins no longer show a Signed chip. ([#921](https://github.com/HolyArrs/HolyArrs/issues/921))
- The bell counts the same alerts the panel shows. ([#909](https://github.com/HolyArrs/HolyArrs/issues/909))
- The alerts panel scrolls so pinned rows aren't cut off. ([#936](https://github.com/HolyArrs/HolyArrs/issues/936))
- The same Downloader warning names the shared category. ([#952](https://github.com/HolyArrs/HolyArrs/issues/952))
- Paused search-only Sources retry once their wait is over. ([#711](https://github.com/HolyArrs/HolyArrs/issues/711))
- Home no longer waits for pictures on every visit. ([#758](https://github.com/HolyArrs/HolyArrs/issues/758))
- Partly fixed: tvdb:<id> search without a TheTVDB key says why. ([#732](https://github.com/HolyArrs/HolyArrs/issues/732))
### Security
- Plugins trust a new main signing key and an offline backup key. ([#960](https://github.com/HolyArrs/HolyArrs/pull/960))

## [1.3.4] - 2026-11-26
### Added
- Outside links now sit higher on the title page. ([#745](https://github.com/HolyArrs/HolyArrs/issues/745))
- Music import shows which artist is which in the match list. ([#741](https://github.com/HolyArrs/HolyArrs/issues/741))
### Fixed
- 4K files with no quality in the name now show as 4K. ([#874](https://github.com/HolyArrs/HolyArrs/issues/874))
- Episode names from TheTVDB come in your language. ([#769](https://github.com/HolyArrs/HolyArrs/issues/769))
- Future-only show asks with nothing listed show Upcoming, not Processing. ([#716](https://github.com/HolyArrs/HolyArrs/issues/716))
- Deleted files leave the holding folder right on their keep time. ([#802](https://github.com/HolyArrs/HolyArrs/issues/802))
- Removing an artist stops its running refresh. ([#805](https://github.com/HolyArrs/HolyArrs/issues/805))
- Sync fix only retimes subtitles HolyArrs saved. ([#837](https://github.com/HolyArrs/HolyArrs/issues/837))
- Who watched what opens when two accounts share a name. ([#734](https://github.com/HolyArrs/HolyArrs/issues/734))
### Security
- Thanks to Andreas DÃƒÂ¸hl for reporting the signing-key gap fixed in 1.3.2. ([#839](https://github.com/HolyArrs/HolyArrs/pull/839))

## [1.3.3] - 2026-11-26
### Fixed
- Sources work through an HTTP proxy like Gluetun again. ([#768](https://github.com/HolyArrs/HolyArrs/issues/768))
- Pick rules in Check releases can be changed from Standard. ([#714](https://github.com/HolyArrs/HolyArrs/issues/714))
- SABnzbd downloads import when the job folder is the save folder. ([#861](https://github.com/HolyArrs/HolyArrs/issues/861))
- Knaben feed checks ask only for the kinds you want. ([#806](https://github.com/HolyArrs/HolyArrs/issues/806))
- Developer plugins with settings show the Settings button. ([#834](https://github.com/HolyArrs/HolyArrs/issues/834))
- Install on a developer plugin's card uses its folder. ([#835](https://github.com/HolyArrs/HolyArrs/issues/835))
- Owner hosts keep every port saved for a host name. ([#836](https://github.com/HolyArrs/HolyArrs/issues/836))
- History shows subtitle and cleanup details. ([#823](https://github.com/HolyArrs/HolyArrs/issues/823))
- Import takes a release the Pick rules chose as equal. ([#826](https://github.com/HolyArrs/HolyArrs/issues/826))
### Changed
- Cleanup says All languages, with a hint. ([#824](https://github.com/HolyArrs/HolyArrs/issues/824))

## [1.3.2] - 2026-11-26
### Added
- Import files by hand right from the Library Add menu. ([#692](https://github.com/HolyArrs/HolyArrs/issues/692))
- Movie files are checked before import: length, video and audio. ([#611](https://github.com/HolyArrs/HolyArrs/issues/611))
- Plugins can open a site's bot check for you. ([#865](https://github.com/HolyArrs/HolyArrs/issues/865)) ([#918](https://github.com/HolyArrs/HolyArrs/pull/918))
- Approved anime can go to its own folder. ([#855](https://github.com/HolyArrs/HolyArrs/pull/855))
- Delete a single movie file from the Library tab. ([#821](https://github.com/HolyArrs/HolyArrs/issues/821))
- Import a library keeps going with the page closed. ([#712](https://github.com/HolyArrs/HolyArrs/issues/712))
- Pick rules get an SDR 4K trait and catch more AI upscales. ([#610](https://github.com/HolyArrs/HolyArrs/issues/610))
- Pick anyway on a season search takes releases named for the show. ([#764](https://github.com/HolyArrs/HolyArrs/issues/764))
- YTS is built in as a movie search and feed. ([#817](https://github.com/HolyArrs/HolyArrs/pull/817))
- Titlovi joins the subtitle sites. ([#688](https://github.com/HolyArrs/HolyArrs/pull/688))
- The owner and an API key can come from files at start. ([#660](https://github.com/HolyArrs/HolyArrs/pull/660))
- Discord Alerts come as one card with the poster, and mark upgrades. ([#733](https://github.com/HolyArrs/HolyArrs/issues/733))
- The Alerts panel shows an alert's full text. ([#852](https://github.com/HolyArrs/HolyArrs/pull/852))
- Library alerts open their title; search alerts name show and episode. ([#830](https://github.com/HolyArrs/HolyArrs/issues/830))
- A plugin can bring its own download type. ([#864](https://github.com/HolyArrs/HolyArrs/pull/864))
- A plugin can list and remove its own links. ([#854](https://github.com/HolyArrs/HolyArrs/pull/854))
- The approve screen shows the remote-access warning. ([#699](https://github.com/HolyArrs/HolyArrs/issues/699))
- The No file lock tag explains what it means. ([#698](https://github.com/HolyArrs/HolyArrs/issues/698))
- Download counts show on first view and on Language Packs. ([#851](https://github.com/HolyArrs/HolyArrs/pull/851))
- A movie in a 1080p and a 4K Radarr becomes one title. ([#648](https://github.com/HolyArrs/HolyArrs/pull/648))
- Files keep scene name and group, and score with the original language. ([#783](https://github.com/HolyArrs/HolyArrs/issues/783))
- One Source per site when Prowlarr, Sonarr and Radarr are imported. ([#669](https://github.com/HolyArrs/HolyArrs/pull/669))
- Naming comes over with the Radarr-style words. ([#857](https://github.com/HolyArrs/HolyArrs/issues/857))
- Removing a copy's protection asks in the app's own dialog. ([#150](https://github.com/HolyArrs/HolyArrs/issues/150))
- Show settings get a Future seasons only option. ([#720](https://github.com/HolyArrs/HolyArrs/issues/720)) ([#721](https://github.com/HolyArrs/HolyArrs/issues/721))
### Fixed
- Back keeps you on the Explore or New & Popular tab. ([#753](https://github.com/HolyArrs/HolyArrs/pull/753))
- Each watch link shows once when a server is added twice. ([#717](https://github.com/HolyArrs/HolyArrs/issues/717))
- Rescan commands rescan the title, or the whole Library. ([#808](https://github.com/HolyArrs/HolyArrs/issues/808))
- Shows with hundreds of episodes on a network share now import. ([#682](https://github.com/HolyArrs/HolyArrs/issues/682))
- A show no longer takes another show's picture or episodes. ([#342](https://github.com/HolyArrs/HolyArrs/issues/342))
- Feed checks no longer time out on big libraries. ([#747](https://github.com/HolyArrs/HolyArrs/issues/747))
- SABnzbd speed goes only to jobs that are downloading. ([#838](https://github.com/HolyArrs/HolyArrs/issues/838))
- Empty Usenet job folders are deleted after a move import. ([#724](https://github.com/HolyArrs/HolyArrs/issues/724))
- Imports retry when files from a remote downloader arrive late. ([#829](https://github.com/HolyArrs/HolyArrs/pull/829))
- qBittorrent works behind proxies that compress answers, like qui. ([#846](https://github.com/HolyArrs/HolyArrs/pull/846))
- DUAL or MULTi names now say audio is checked at import. ([#797](https://github.com/HolyArrs/HolyArrs/issues/797))
- German DL keeps the original language in imported Pick rules. ([#858](https://github.com/HolyArrs/HolyArrs/issues/858))
- MULTi releases without your language are skipped before download. ([#750](https://github.com/HolyArrs/HolyArrs/pull/750))
- "amp" in a release name matches "&". ([#762](https://github.com/HolyArrs/HolyArrs/issues/762))
- Anime names with alt-titles or [Group][Title][Episode] read right. ([#763](https://github.com/HolyArrs/HolyArrs/issues/763))
- MKV audio with no language tag is read as English. ([#850](https://github.com/HolyArrs/HolyArrs/pull/850))
- IPTorrents sizes with odd spaces are read right. ([#833](https://github.com/HolyArrs/HolyArrs/pull/833))
- Single sign-on started from another address goes through. ([#708](https://github.com/HolyArrs/HolyArrs/issues/708))
- An expired sign-in goes to sign-in, not stuck on Reconnecting. ([#793](https://github.com/HolyArrs/HolyArrs/issues/793))
- Only warnings and errors light the Settings dot. ([#786](https://github.com/HolyArrs/HolyArrs/issues/786))
- Plugin limit labels stay whole and boxes stay on one line. ([#862](https://github.com/HolyArrs/HolyArrs/issues/862))
- The report says tags stay behind, not that HolyArrs has none. ([#672](https://github.com/HolyArrs/HolyArrs/issues/672))
- Forgetting saved keys while HolyArrs runs now says how. ([#676](https://github.com/HolyArrs/HolyArrs/issues/676))
- An empty show folder no longer breaks an import. ([#845](https://github.com/HolyArrs/HolyArrs/pull/845))
- Who watched what no longer breaks on two same-name accounts. ([#734](https://github.com/HolyArrs/HolyArrs/issues/734))
- Old import reports open, and plugin screens drop garbled symbols. ([#925](https://github.com/HolyArrs/HolyArrs/pull/925))
### Changed
- The key icon's bar starts at the ring's edge. ([#683](https://github.com/HolyArrs/HolyArrs/issues/683))
- Plain permission names, full-width own-server box, one-line TV shows button. ([#945](https://github.com/HolyArrs/HolyArrs/pull/945))
### Security
- Release builds keep signing keys apart and ship with provenance. ([#839](https://github.com/HolyArrs/HolyArrs/pull/839))

### Thanks

Thanks to [@dhruv1220](https://github.com/HolyArrs/HolyArrs/pull/812), [@NotCavnfox](https://github.com/HolyArrs/HolyArrs/pull/854), [@diblaze](https://github.com/HolyArrs/HolyArrs/pull/673), [@lancewilhelm](https://github.com/HolyArrs/HolyArrs/pull/840), [@mbartsch](https://github.com/HolyArrs/HolyArrs/pull/817), [@wai-lau](https://github.com/HolyArrs/HolyArrs/pull/772), [@wlatic](https://github.com/HolyArrs/HolyArrs/issues/783), [@wozniakpawel](https://github.com/HolyArrs/HolyArrs/pull/918), [u/Blegrand15](https://www.reddit.com/r/HolyArrs/), [@maaximal](https://github.com/HolyArrs/HolyArrs/pull/822), [@prantzos](https://github.com/HolyArrs/HolyArrs/pull/723), [@aguanitallc](https://github.com/HolyArrs/HolyArrs/pull/850), [@ansuehu](https://github.com/HolyArrs/HolyArrs/issues/717), [@aritmp](https://github.com/HolyArrs/HolyArrs/pull/750), [@bobberb](https://github.com/HolyArrs/HolyArrs/pull/660), [@gorpet](https://github.com/HolyArrs/HolyArrs/pull/688), [@sittingmongoose](https://github.com/HolyArrs/HolyArrs/pull/648), [@soybean-alien](https://github.com/HolyArrs/HolyArrs/pull/726), [@sunboyy](https://github.com/HolyArrs/HolyArrs/issues/683), [@toverux](https://github.com/HolyArrs/HolyArrs/issues/682), [@tydude001](https://github.com/HolyArrs/HolyArrs/issues/611), [@venzellucas](https://github.com/HolyArrs/HolyArrs/issues/611), to AlmostEpic89, chesh1r3k and Harybo on Discord, and to [xrandallx](https://community.holyarrs.com/t/398) on the forum.

## [1.3.1] - 2026-11-24
### Added
- Plugins can be told when titles are added, downloaded or requested. ([#707](https://github.com/HolyArrs/HolyArrs/issues/707))
- Developer mode runs the plugin you're building from a folder. ([#728](https://github.com/HolyArrs/HolyArrs/issues/728))
- Test versions let you try a plugin's next version first. ([#729](https://github.com/HolyArrs/HolyArrs/issues/729))
- A Cover art changed Alert, off until you turn it on. ([#730](https://github.com/HolyArrs/HolyArrs/issues/730))

## [1.3.0] - 2026-11-23
### Added
- A plugin system: add features in a sandbox. Tailscale is first. ([#114](https://github.com/HolyArrs/HolyArrs/issues/114))
- Sign in with Trakt, and see IMDb, Rotten Tomatoes and Metacritic scores. ([#556](https://github.com/HolyArrs/HolyArrs/issues/556)) ([#554](https://github.com/HolyArrs/HolyArrs/issues/554))
- Hands-off mode: HolyArrs sends the download and never touches a single file. ([#224](https://github.com/HolyArrs/HolyArrs/issues/224))
- Skip downloads on your streaming services, and spot ones to remove. ([#120](https://github.com/HolyArrs/HolyArrs/issues/120)) ([#143](https://github.com/HolyArrs/HolyArrs/issues/143))
- Requests say when releases were found but none fit the Pick rules. ([#501](https://github.com/HolyArrs/HolyArrs/issues/501))
- Outside lists can follow Trakt charts like trending and box office. ([#153](https://github.com/HolyArrs/HolyArrs/issues/153))
- Pick more than one quality when you ask for a title. ([#335](https://github.com/HolyArrs/HolyArrs/issues/335))
- Request a whole movie series in one go. ([#104](https://github.com/HolyArrs/HolyArrs/issues/104))
- Bigger browse-row arrows, and a setting to turn hover previews off. ([#541](https://github.com/HolyArrs/HolyArrs/issues/541))
- Rotating Home and Explore row titles in all 44 languages. ([#441](https://github.com/HolyArrs/HolyArrs/issues/441))
- Title pages list what a title contains, like nudity or gore. ([#122](https://github.com/HolyArrs/HolyArrs/issues/122))
- Owners and admins see which Explore rows get opened and requested. ([#155](https://github.com/HolyArrs/HolyArrs/issues/155))
- Library stats list watched titles you can clean up. ([#142](https://github.com/HolyArrs/HolyArrs/issues/142))
- Manual import: pick a folder, match files, then move or copy. ([#547](https://github.com/HolyArrs/HolyArrs/issues/547))
- Files on a streaming drive can be linked instead of copied. ([#548](https://github.com/HolyArrs/HolyArrs/issues/548))
- Movies can sit loose with no folders; Libraries can use letter folders. ([#379](https://github.com/HolyArrs/HolyArrs/issues/379)) ([#329](https://github.com/HolyArrs/HolyArrs/issues/329)) ([#419](https://github.com/HolyArrs/HolyArrs/issues/419))
- Watch a folder and import files dropped there. ([#133](https://github.com/HolyArrs/HolyArrs/issues/133))
- Default audio language for new titles, with bulk apply. ([#439](https://github.com/HolyArrs/HolyArrs/issues/439))
- Open a title in Plex, Jellyfin or Emby. ([#455](https://github.com/HolyArrs/HolyArrs/issues/455))
- {tmdb} and {tvdb} naming tokens, Plex-style braces and editions. ([#459](https://github.com/HolyArrs/HolyArrs/issues/459)) ([#514](https://github.com/HolyArrs/HolyArrs/issues/514))
- Full release dates on movie posters. ([#494](https://github.com/HolyArrs/HolyArrs/issues/494))
- Current file points shown next to good enough points. ([#465](https://github.com/HolyArrs/HolyArrs/issues/465))
- Library issues say what's wrong instead of To review. ([#517](https://github.com/HolyArrs/HolyArrs/issues/517))
- Big libraries can raise the write time limit with HOLYARRS_WRITE_CAP. ([#644](https://github.com/HolyArrs/HolyArrs/issues/644))
- Failed downloads reuse the search results already found. ([#127](https://github.com/HolyArrs/HolyArrs/issues/127))
- Better download controls on the Calendar. ([#404](https://github.com/HolyArrs/HolyArrs/issues/404))
- A close button on the Downloads detail pane. ([#588](https://github.com/HolyArrs/HolyArrs/issues/588))
- New guide: send downloads through a VPN with gluetun. ([#462](https://github.com/HolyArrs/HolyArrs/issues/462))
- Failed imports retry on their own, or tap Retry import. ([#602](https://github.com/HolyArrs/HolyArrs/issues/602))
- SABnzbd and NZBGet get a Remove after import switch. ([#662](https://github.com/HolyArrs/HolyArrs/issues/662))
- Choose a release shows every release's points and reasons. ([#539](https://github.com/HolyArrs/HolyArrs/issues/539)) ([#456](https://github.com/HolyArrs/HolyArrs/issues/456))
- Choose a release says when Pick rules changed since the search. ([#574](https://github.com/HolyArrs/HolyArrs/issues/574))
- Check how a release name is read, from a card or API. ([#538](https://github.com/HolyArrs/HolyArrs/issues/538))
- Pick rules can reorder quality steps. ([#386](https://github.com/HolyArrs/HolyArrs/issues/386))
- Pick rules can wait for a dub in your language. ([#128](https://github.com/HolyArrs/HolyArrs/issues/128))
- Pick rules can ask for French versions: VFF, VFQ, VFI, VF2. ([#544](https://github.com/HolyArrs/HolyArrs/issues/544))
- Releases with a resolution but no source are allowed as TV quality. ([#493](https://github.com/HolyArrs/HolyArrs/issues/493))
- 4K quality names say 2160p too. ([#454](https://github.com/HolyArrs/HolyArrs/issues/454))
- IPTorrents signs in with user ID and passkey. ([#522](https://github.com/HolyArrs/HolyArrs/issues/522))
- Alternative series titles are searched. ([#359](https://github.com/HolyArrs/HolyArrs/issues/359))
- New people get a short welcome on Home on their first visit. ([#500](https://github.com/HolyArrs/HolyArrs/issues/500))
- Single sign-on groups can set each person's role. ([#156](https://github.com/HolyArrs/HolyArrs/issues/156))
- Forgot password? gives a one-time code in the container log. ([#451](https://github.com/HolyArrs/HolyArrs/issues/451))
- Invite links can take several people, with no end date. ([#499](https://github.com/HolyArrs/HolyArrs/issues/499))
- Each schedule row shows its last run, time taken and result. ([#518](https://github.com/HolyArrs/HolyArrs/issues/518))
- Setup picks language, media server, old apps and folders; import runs alongside. ([#606](https://github.com/HolyArrs/HolyArrs/issues/606))
- Folders step: one column per part, with each folder's found count. ([#606](https://github.com/HolyArrs/HolyArrs/issues/606))
- Sources and Downloads show as rows, like Parts. ([#606](https://github.com/HolyArrs/HolyArrs/issues/606))
- Prowlarr and Jackett forms find the app and fetch its key. ([#606](https://github.com/HolyArrs/HolyArrs/issues/606))
- Setup finds Seerr and Overseerr, and retries before saying none. ([#596](https://github.com/HolyArrs/HolyArrs/issues/596))
- A "Tell me about new versions" switch next to the install mode. ([#387](https://github.com/HolyArrs/HolyArrs/issues/387))
- Unraid /config on /mnt/user starts on its own. ([#512](https://github.com/HolyArrs/HolyArrs/issues/512))
- The Mac start-up page shows how to skip the /config check. ([#210](https://github.com/HolyArrs/HolyArrs/issues/210))
- Release names in Choose a release open their page on the Source. ([#658](https://github.com/HolyArrs/HolyArrs/issues/658))
- Pick rules can block a release group, also from a release. ([#612](https://github.com/HolyArrs/HolyArrs/issues/612))
- Pick rules set a size per quality step, and replace files under the minimum. ([#614](https://github.com/HolyArrs/HolyArrs/issues/614))
- Pick rules can prefer releases your devices play without transcoding. ([#129](https://github.com/HolyArrs/HolyArrs/issues/129))
- Back from a movie keeps your Search words and results. ([#630](https://github.com/HolyArrs/HolyArrs/issues/630))
- Search prefers a pack that covers more missing seasons. ([#520](https://github.com/HolyArrs/HolyArrs/issues/520))
- Search by hand works on unreleased and same-day episodes. ([#546](https://github.com/HolyArrs/HolyArrs/issues/546))
- Episode Search says when a found release could not be sent. ([#578](https://github.com/HolyArrs/HolyArrs/issues/578))
- Import asks whether to keep your file names or rename them. ([#609](https://github.com/HolyArrs/HolyArrs/issues/609))
- Add an app finds old apps on your network, through Overseerr too. ([#596](https://github.com/HolyArrs/HolyArrs/issues/596))
- Bring your download history over from Sonarr and Radarr. ([#157](https://github.com/HolyArrs/HolyArrs/issues/157))
- Import full quality profiles from Sonarr and Radarr. ([#382](https://github.com/HolyArrs/HolyArrs/issues/382))
- Stop looking for deleted titles; the old apps' blocklist comes across. ([#562](https://github.com/HolyArrs/HolyArrs/issues/562))
- Big imports wait out the metadata server's limits and show how long. ([#607](https://github.com/HolyArrs/HolyArrs/issues/607))
- The old-app API takes Kometa's bulk add, edit and delete calls. ([#646](https://github.com/HolyArrs/HolyArrs/issues/646))
- Phone apps can search by hand and remove queue items. ([#650](https://github.com/HolyArrs/HolyArrs/issues/650))
- Clean subtitles after they're saved, per language, with Clean again. ([#331](https://github.com/HolyArrs/HolyArrs/issues/331))
- Polish and Chinese subtitle sites, and TVsubtitles finds results again. ([#560](https://github.com/HolyArrs/HolyArrs/issues/560))
- Default audio and subtitle language set in Plex or Jellyfin. ([#126](https://github.com/HolyArrs/HolyArrs/issues/126))
- History says what happened to each subtitle, and media servers refresh after a save. ([#624](https://github.com/HolyArrs/HolyArrs/issues/624))
- Navidrome and other Subsonic servers hear about new music. ([#125](https://github.com/HolyArrs/HolyArrs/issues/125))
- Each plugin gets only the access you approve when you install it. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- 87 permissions, and each one is refused outside its scope. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- Hands-off mode keeps plugins from changing, moving or deleting files. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- Link a plugin to your account to act for you. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- Requests and History show "via plugin" when a plugin made them. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- Download clients and Sources can be added "From a plugin". ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- Plugin pages show on the plugin's card. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- A plugin update that asks for more waits for your approval. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- An activity log shows what each plugin did, allowed or refused. ([#431](https://github.com/HolyArrs/HolyArrs/issues/431))
- Remote access works for any tunnel plugin; change the address, or use plain http. ([#115](https://github.com/HolyArrs/HolyArrs/issues/115))
- arr API answers phone apps such as Helmarr. ([#552](https://github.com/HolyArrs/HolyArrs/issues/552))
- Kodi refreshes its library after each import. ([#652](https://github.com/HolyArrs/HolyArrs/issues/652))
- Add a Plex server by picking it from your Plex account. ([#618](https://github.com/HolyArrs/HolyArrs/issues/618))
- Automatic updates, and roll back an update in one click. ([#146](https://github.com/HolyArrs/HolyArrs/issues/146)) ([#154](https://github.com/HolyArrs/HolyArrs/issues/154))
- Title logos and taglines follow your display language. ([#513](https://github.com/HolyArrs/HolyArrs/issues/513))
- TheTVDB fields say which key to use, plus a Get a key link. ([#449](https://github.com/HolyArrs/HolyArrs/issues/449))
### Fixed
- hover previews no longer cover the row arrows. ([#542](https://github.com/HolyArrs/HolyArrs/issues/542))
- the Explore Add box always finishes loading. ([#447](https://github.com/HolyArrs/HolyArrs/issues/447)) ([#600](https://github.com/HolyArrs/HolyArrs/issues/600))
- Add from a hover card loads its defaults. ([#525](https://github.com/HolyArrs/HolyArrs/issues/525))
- request emails to several people go out one per person. ([#535](https://github.com/HolyArrs/HolyArrs/issues/535))
- Requests load past 200, and Approve all takes every one. ([#597](https://github.com/HolyArrs/HolyArrs/issues/597))
- Explore and Home fill in right after a fresh install. ([#586](https://github.com/HolyArrs/HolyArrs/issues/586))
- imports over a file row marked missing no longer fail. ([#670](https://github.com/HolyArrs/HolyArrs/issues/670))
- scans no longer freeze on two same-name folders. ([#452](https://github.com/HolyArrs/HolyArrs/issues/452)) ([#629](https://github.com/HolyArrs/HolyArrs/issues/629))
- collection packs import each movie in its own place. ([#505](https://github.com/HolyArrs/HolyArrs/issues/505)) ([#506](https://github.com/HolyArrs/HolyArrs/issues/506))
- moves check the whole file before removing the old one. ([#635](https://github.com/HolyArrs/HolyArrs/issues/635))
- adopting a movie folder never takes a trailer as the movie. ([#639](https://github.com/HolyArrs/HolyArrs/issues/639))
- a deleted title can be deleted again or added back. ([#613](https://github.com/HolyArrs/HolyArrs/issues/613))
- long Movies lists no longer hang Safari. ([#601](https://github.com/HolyArrs/HolyArrs/issues/601))
- the original-language chip shows a globe, not a speaker. ([#579](https://github.com/HolyArrs/HolyArrs/issues/579))
- files replaced by an upgrade show in Recently deleted. ([#489](https://github.com/HolyArrs/HolyArrs/issues/489))
- the Columns picker shows every column, Status included. ([#483](https://github.com/HolyArrs/HolyArrs/issues/483))
- folders are found on Linux whatever their letter case. ([#437](https://github.com/HolyArrs/HolyArrs/issues/437))
- AVI and M2TS files are read, not marked unreadable. ([#496](https://github.com/HolyArrs/HolyArrs/issues/496))
- big show imports no longer stop on "a write took too long". ([#446](https://github.com/HolyArrs/HolyArrs/issues/446))
- an https Downloader isn't switched to http by a 400 page. ([#667](https://github.com/HolyArrs/HolyArrs/issues/667))
- hybrid torrents in qBittorrent are no longer called removed. ([#649](https://github.com/HolyArrs/HolyArrs/issues/649))
- season packs no longer stick at Importing when an episode waits. ([#632](https://github.com/HolyArrs/HolyArrs/issues/632))
- Test on a Downloader checks what you just typed, address and password included, before you save. ([#628](https://github.com/HolyArrs/HolyArrs/issues/628)) ([#666](https://github.com/HolyArrs/HolyArrs/issues/666))
- other apps' downloads ask for a match only in your categories. ([#584](https://github.com/HolyArrs/HolyArrs/issues/584))
- long failure text stays inside its row. ([#585](https://github.com/HolyArrs/HolyArrs/issues/585))
- qBittorrent's temporary folder no longer breaks imports. ([#617](https://github.com/HolyArrs/HolyArrs/issues/617))
- aria2 magnets follow the real download, not the metadata step. ([#460](https://github.com/HolyArrs/HolyArrs/issues/460))
- rdt-client works again as a qBittorrent Downloader. ([#550](https://github.com/HolyArrs/HolyArrs/issues/550))
- qBittorrent closing an idle connection no longer stops grabs. ([#461](https://github.com/HolyArrs/HolyArrs/issues/461))
- seeding cleanup waits for the goal on paused torrents. ([#469](https://github.com/HolyArrs/HolyArrs/issues/469))
- partly imported torrents show what they wait for, and never hang. ([#521](https://github.com/HolyArrs/HolyArrs/issues/521))
- removed downloads leave the Downloads page. ([#508](https://github.com/HolyArrs/HolyArrs/issues/508))
- unpacked scene files named "group-title" import. ([#527](https://github.com/HolyArrs/HolyArrs/issues/527))
- a failed Move and Replace never puts the old file back. ([#637](https://github.com/HolyArrs/HolyArrs/issues/637))
- tag-routed folders on two disks stop giving false warnings. ([#504](https://github.com/HolyArrs/HolyArrs/issues/504))
- Movies and Shows on separate disks no longer warn about hardlinks. ([#664](https://github.com/HolyArrs/HolyArrs/issues/664))
- iPlayarr and other SABnzbd-like apps pass Test. ([#663](https://github.com/HolyArrs/HolyArrs/issues/663))
- accented titles like "PokÃƒÂ©mon" find results. ([#440](https://github.com/HolyArrs/HolyArrs/issues/440)) ([#509](https://github.com/HolyArrs/HolyArrs/issues/509))
- apostrophes in show names no longer break Torznab searches. ([#271](https://github.com/HolyArrs/HolyArrs/issues/271))
- shows with a non-Latin original name search their other names too. ([#537](https://github.com/HolyArrs/HolyArrs/issues/537))
- releases with a local title plus the original title match. ([#484](https://github.com/HolyArrs/HolyArrs/issues/484))
- BRRip, WebHD and UHDBD names read the right quality. ([#543](https://github.com/HolyArrs/HolyArrs/issues/543)) ([#497](https://github.com/HolyArrs/HolyArrs/issues/497)) ([#453](https://github.com/HolyArrs/HolyArrs/issues/453)) ([#575](https://github.com/HolyArrs/HolyArrs/issues/575))
- French and Ukrainian language tags read right. ([#526](https://github.com/HolyArrs/HolyArrs/issues/526)) ([#468](https://github.com/HolyArrs/HolyArrs/issues/468))
- the all-reasons link no longer looks like a failure. ([#576](https://github.com/HolyArrs/HolyArrs/issues/576))
- the release sheet keeps its height while you filter. ([#577](https://github.com/HolyArrs/HolyArrs/issues/577))
- Choose a release with no Source says so at once. ([#530](https://github.com/HolyArrs/HolyArrs/issues/530))
- Test spots Prowlarr or Jackett on any port. ([#533](https://github.com/HolyArrs/HolyArrs/issues/533))
- a big Source can be deleted. ([#573](https://github.com/HolyArrs/HolyArrs/issues/573))
- big libraries open a title's release list fast. ([#470](https://github.com/HolyArrs/HolyArrs/issues/470))
- old search results are cleaned up daily. ([#532](https://github.com/HolyArrs/HolyArrs/issues/532))
- single sign-on with Google works. ([#568](https://github.com/HolyArrs/HolyArrs/issues/568))
- no more sign-outs about an hour after signing in. ([#599](https://github.com/HolyArrs/HolyArrs/issues/599))
- owners who set up with single sign-on can make protected changes. ([#570](https://github.com/HolyArrs/HolyArrs/issues/570))
- profile pictures up to 5 MB are accepted. ([#619](https://github.com/HolyArrs/HolyArrs/issues/619))
- the Plex sign-in window closes when sign-in ends. ([#595](https://github.com/HolyArrs/HolyArrs/issues/595))
- a new display name shows on Home. ([#540](https://github.com/HolyArrs/HolyArrs/issues/540))
- Jellyfin sign-in only says "account turned off" when it is. ([#529](https://github.com/HolyArrs/HolyArrs/issues/529))
- iPhone no longer zooms in when you tap a text field. ([#572](https://github.com/HolyArrs/HolyArrs/issues/572))
- container health checks pass with sign-in on, using the open /ping. ([#510](https://github.com/HolyArrs/HolyArrs/issues/510))
- coming back to a hidden tab reconnects at once. ([#480](https://github.com/HolyArrs/HolyArrs/issues/480))
- an imported Prowlarr key is reused only by the owner. ([#606](https://github.com/HolyArrs/HolyArrs/issues/606))
- even spacing in setup; the warning no longer touches buttons. ([#594](https://github.com/HolyArrs/HolyArrs/issues/594))
- the welcome page has no white strip on the right. ([#598](https://github.com/HolyArrs/HolyArrs/issues/598))
- Change edits an item where it sits in Settings. ([#592](https://github.com/HolyArrs/HolyArrs/issues/592))
- Tab moves from Password straight to Confirm password. ([#606](https://github.com/HolyArrs/HolyArrs/issues/606))
- German-only Pick rules turn away untagged English releases. ([#589](https://github.com/HolyArrs/HolyArrs/issues/589))
- upgrades follow points-then-quality for files you already have. ([#571](https://github.com/HolyArrs/HolyArrs/issues/571))
- RuTracker names with [year, ...] read the right title. ([#620](https://github.com/HolyArrs/HolyArrs/issues/620))
- Choose a release compares releases for the same episode only. ([#590](https://github.com/HolyArrs/HolyArrs/issues/590))
- episodes are freed after a failed season pack grab. ([#625](https://github.com/HolyArrs/HolyArrs/issues/625)) ([#616](https://github.com/HolyArrs/HolyArrs/issues/616))
- SABnzbd season packs in nested folders import every episode. ([#608](https://github.com/HolyArrs/HolyArrs/issues/608))
- Check again on a failed season pack skips a fresh download. ([#603](https://github.com/HolyArrs/HolyArrs/issues/603))
- an old two-episode file stays when one new episode fails. ([#633](https://github.com/HolyArrs/HolyArrs/issues/633))
- multi-episode files like 1x01-02 and S01E01-02 read as several episodes. ([#474](https://github.com/HolyArrs/HolyArrs/issues/474)) ([#495](https://github.com/HolyArrs/HolyArrs/issues/495))
- new episodes reuse an existing season folder. ([#549](https://github.com/HolyArrs/HolyArrs/issues/549))
- folder import finds shows with release details in the name. ([#536](https://github.com/HolyArrs/HolyArrs/issues/536))
- import keeps a Downloader that is already there, no second copy. ([#593](https://github.com/HolyArrs/HolyArrs/issues/593))
- import names the old folders this server can't reach. ([#587](https://github.com/HolyArrs/HolyArrs/issues/587))
- approved Seerr requests no longer come over as Waiting. ([#583](https://github.com/HolyArrs/HolyArrs/issues/583))
- Sonarr's Range and Prefixed Range episode styles are no longer swapped. ([#655](https://github.com/HolyArrs/HolyArrs/issues/655))
- episodes switched off in Sonarr stay off after import. ([#661](https://github.com/HolyArrs/HolyArrs/issues/661))
- format rules from Sonarr or Radarr backups keep their conditions. ([#654](https://github.com/HolyArrs/HolyArrs/issues/654))
- imported profiles with merged quality groups rank by points. ([#623](https://github.com/HolyArrs/HolyArrs/issues/623))
- Telegram, ntfy, Gotify and Pushover Alerts come across. ([#380](https://github.com/HolyArrs/HolyArrs/issues/380))
- shows, movies and music each keep their own naming. ([#485](https://github.com/HolyArrs/HolyArrs/issues/485))
- large Sonarr libraries import. ([#503](https://github.com/HolyArrs/HolyArrs/issues/503))
- slow lookups no longer stop an import. ([#486](https://github.com/HolyArrs/HolyArrs/issues/486))
- unmonitored Radarr movies get details and posters. ([#477](https://github.com/HolyArrs/HolyArrs/issues/477))
- ITA in a file name sets the language of untagged audio. ([#476](https://github.com/HolyArrs/HolyArrs/issues/476))
- imported SABnzbd and qBittorrent keep the right port and path. ([#375](https://github.com/HolyArrs/HolyArrs/issues/375))
- Chinese subtitles: pick Simplified, Traditional or Cantonese. ([#507](https://github.com/HolyArrs/HolyArrs/issues/507))
- Choose a subtitle always lists results. ([#511](https://github.com/HolyArrs/HolyArrs/issues/511))
- trailers no longer log a subtitle error. ([#471](https://github.com/HolyArrs/HolyArrs/issues/471))
- scanned music matches your artists' tracks; the rest is listed. ([#519](https://github.com/HolyArrs/HolyArrs/issues/519))
- music files can be ticked in Import files by hand. ([#406](https://github.com/HolyArrs/HolyArrs/issues/406))
- adopting one artist works. ([#490](https://github.com/HolyArrs/HolyArrs/issues/490))
- "Lisa Lisa" no longer scores 100% for "Lisa Knapp". ([#545](https://github.com/HolyArrs/HolyArrs/issues/545))
- backups over 2 GiB restore, and slow uploads finish. ([#642](https://github.com/HolyArrs/HolyArrs/issues/642))
### Changed
- a view picked on Movies, Shows or All applies everywhere. ([#564](https://github.com/HolyArrs/HolyArrs/issues/564))
- stalled downloads keep release and files; Status flags a stopped Downloader. ([#443](https://github.com/HolyArrs/HolyArrs/issues/443))
- a release that keeps stalling waits longer before each re-send. ([#580](https://github.com/HolyArrs/HolyArrs/issues/580))
- imported Downloaders keep the old apps' categories; missing ones are made. ([#591](https://github.com/HolyArrs/HolyArrs/issues/591))
- English is built in; Language packs adds the rest, picked in setup. ([#582](https://github.com/HolyArrs/HolyArrs/issues/582))

## 1.2.0

### Added

- Tap the red dot to see what needs attention. Fixed warnings clear. ([#409](https://github.com/HolyArrs/HolyArrs/issues/409)) ([#410](https://github.com/HolyArrs/HolyArrs/issues/410))
- Connection tests name the exact problem and what a name became. ([#411](https://github.com/HolyArrs/HolyArrs/issues/411)) ([#434](https://github.com/HolyArrs/HolyArrs/issues/434))
- Plex labels requested titles with your own label text. ([#407](https://github.com/HolyArrs/HolyArrs/issues/407))
- The owner's requests can wait for approval too. ([#421](https://github.com/HolyArrs/HolyArrs/issues/421))
- Add dialogs remember your last Search when added choice. ([#437](https://github.com/HolyArrs/HolyArrs/issues/437))
- New names can use your language, and {title_first} for first letters. ([#437](https://github.com/HolyArrs/HolyArrs/issues/437))
- File names can carry {audio} and {hdr}; dotted names lose double dots. ([#397](https://github.com/HolyArrs/HolyArrs/issues/397))
- Import files by hand works for music. ([#406](https://github.com/HolyArrs/HolyArrs/issues/406))
- Broken files are checked after download. ([#138](https://github.com/HolyArrs/HolyArrs/issues/138))
- See which Trakt list added a title. ([#124](https://github.com/HolyArrs/HolyArrs/issues/124))
- Shows can be kept apart from anime. ([#361](https://github.com/HolyArrs/HolyArrs/issues/361))
- A Watched mark on titles, and a Watched by anyone filter. ([#385](https://github.com/HolyArrs/HolyArrs/issues/385))
- Big libraries scan in minutes on first import. ([#425](https://github.com/HolyArrs/HolyArrs/issues/425))
- Send a Source's grabs to one chosen Downloader. ([#402](https://github.com/HolyArrs/HolyArrs/issues/402))
- Delete a person from Users. ([#378](https://github.com/HolyArrs/HolyArrs/issues/378))
- Connect apps over MCP with keys you control. ([#81](https://github.com/HolyArrs/HolyArrs/issues/81))
- Badges, dates and row titles show in all 44 languages. ([#352](https://github.com/HolyArrs/HolyArrs/issues/352))
- Say so when a router's proxy sends lookups to a fake address. ([#432](https://github.com/HolyArrs/HolyArrs/issues/432))
- Saving says why when HolyArrs is opened by an unknown name. ([#436](https://github.com/HolyArrs/HolyArrs/issues/436))
- Add your own certificate authority to the container. ([#389](https://github.com/HolyArrs/HolyArrs/issues/389))
- Run HolyArrs as a Proxmox LXC. ([#348](https://github.com/HolyArrs/HolyArrs/issues/348))
- Open a title in Jellyfin or Emby from its page. ([#415](https://github.com/HolyArrs/HolyArrs/issues/415))
- Outside lists can read MDBList lists. ([#417](https://github.com/HolyArrs/HolyArrs/issues/417))
- arr API works with more dashboards and phone apps. ([#333](https://github.com/HolyArrs/HolyArrs/issues/333))

### Changed

- A bracket in a file name drops out when all its words are empty, such as `[imdbid-{imdb}]` with no IMDb id. ([#397](https://github.com/HolyArrs/HolyArrs/pull/397))
- A torrent whose files are gone from the download folder waits in Review and names the missing file.
- The menu groups Downloads and History under Activity, and Status and Settings under System.
- Status has a Support tab with ways to help HolyArrs, and Support HolyArrs sits in the account menu.
- Phone layouts fit better: tighter tops on Home, Explore and New & Popular, and long tile names wrap.
- Small polish across Home, Library, Downloads, History and Settings: long labels wrap instead of being cut, one button and count style, a 24px Downloads menu target, and the More actions menu opens above the top bar.

### Fixed

- Requests no longer stay Failed after a movie is added back. ([#408](https://github.com/HolyArrs/HolyArrs/issues/408))
- Requests that came from Seerr can be removed. ([#365](https://github.com/HolyArrs/HolyArrs/issues/365))
- Movies reuse a folder that differs only by case or accents. ([#437](https://github.com/HolyArrs/HolyArrs/issues/437))
- Import a library looks in subfolders. ([#379](https://github.com/HolyArrs/HolyArrs/issues/379))
- Import a library handles huge libraries. ([#374](https://github.com/HolyArrs/HolyArrs/issues/374))
- Radarr imports link the files already on disk. ([#391](https://github.com/HolyArrs/HolyArrs/issues/391))
- Movie import uses title aliases, and Review can import the file. ([#308](https://github.com/HolyArrs/HolyArrs/issues/308))
- The Movies page opens fast. ([#363](https://github.com/HolyArrs/HolyArrs/issues/363))
- Poster pictures use the URL base. ([#336](https://github.com/HolyArrs/HolyArrs/issues/336))
- Cunk on Earth and similar shows import. ([#339](https://github.com/HolyArrs/HolyArrs/issues/339))
- Pick anyway on a movie sends it, with no episode error. ([#438](https://github.com/HolyArrs/HolyArrs/issues/438))
- NZBGet grabs work when a link redirects to another host. ([#423](https://github.com/HolyArrs/HolyArrs/issues/423))
- NZBGet gets post-processing settings in the right form. ([#422](https://github.com/HolyArrs/HolyArrs/issues/422))
- rdt-client imports with a leading slash work. ([#377](https://github.com/HolyArrs/HolyArrs/issues/377))
- The ghost torrent Downloader is gone. ([#413](https://github.com/HolyArrs/HolyArrs/issues/413))
- Downloads buttons work right after you allow changes. ([#395](https://github.com/HolyArrs/HolyArrs/issues/395))
- SABnzbd episodes import when the file name hides the episode. ([#312](https://github.com/HolyArrs/HolyArrs/issues/312))
- Shows with a country tag, like The Office (US), match releases. ([#424](https://github.com/HolyArrs/HolyArrs/issues/424))
- A REPACK ranks above the plain copy. ([#412](https://github.com/HolyArrs/HolyArrs/issues/412))
- 720p is no longer read as UHD; HUN reads as Hungarian. ([#414](https://github.com/HolyArrs/HolyArrs/issues/414))
- Show searches send IMDb and TMDB ids. ([#390](https://github.com/HolyArrs/HolyArrs/issues/390))
- A repost marker after the group is no longer the group. ([#400](https://github.com/HolyArrs/HolyArrs/issues/400))
- User invite settings are clearer. ([#337](https://github.com/HolyArrs/HolyArrs/issues/337))
- Make key in Linked apps works on phones. ([#384](https://github.com/HolyArrs/HolyArrs/issues/384))
- Explore waits when the metadata server says it is busy. ([#420](https://github.com/HolyArrs/HolyArrs/issues/420))
- Your own TMDB v3 key works. ([#403](https://github.com/HolyArrs/HolyArrs/issues/403))
- Turned-off backups stop making backups. ([#388](https://github.com/HolyArrs/HolyArrs/issues/388))
- The master key no longer reads missing after a restart. ([#366](https://github.com/HolyArrs/HolyArrs/issues/366))
- First-run Sonarr and Radarr import no longer signs the owner out. ([#345](https://github.com/HolyArrs/HolyArrs/issues/345))
- Allow local network blocks only local addresses. ([#373](https://github.com/HolyArrs/HolyArrs/issues/373))
- Hover previews stay behind the More like this popup. ([#394](https://github.com/HolyArrs/HolyArrs/issues/394))
- Test-only subtitle sites are gone from Settings. ([#383](https://github.com/HolyArrs/HolyArrs/issues/383))

### Docs

- Why an app name works or not when connecting. ([#433](https://github.com/HolyArrs/HolyArrs/issues/433))

### Thanks

Thanks to [@Yakouaho](https://github.com/HolyArrs/HolyArrs/issues/437), [@mrijke](https://github.com/HolyArrs/HolyArrs/pull/397), [@Jaylouisw](https://github.com/HolyArrs/HolyArrs/pull/405), [@biacz](https://github.com/HolyArrs/HolyArrs/pull/415), [@chadouming](https://github.com/HolyArrs/HolyArrs/pull/417), [@danielbaercgn](https://github.com/HolyArrs/HolyArrs/issues/308), [@krayhons](https://github.com/HolyArrs/HolyArrs/issues/308#issuecomment-6862553238), [@JulianAtkins](https://github.com/HolyArrs/HolyArrs/issues/325), [@johngully](https://github.com/HolyArrs/HolyArrs/issues/336), [@zaldev](https://github.com/HolyArrs/HolyArrs/issues/339), [@mimedo](https://github.com/HolyArrs/HolyArrs/issues/348#issuecomment-6862124869), [@stormbyte](https://github.com/HolyArrs/HolyArrs/issues/361), [@ArChAnG3LsFuRy](https://github.com/HolyArrs/HolyArrs/issues/363#issuecomment-6872787622), [@Cavamania](https://github.com/HolyArrs/HolyArrs/issues/373), [@riquecouto](https://github.com/HolyArrs/HolyArrs/issues/377), [@Nviviri](https://github.com/HolyArrs/HolyArrs/issues/390), [@chevalierbenoit](https://github.com/HolyArrs/HolyArrs/issues/390#issuecomment-6912724999), [@irwinthetapemeasure](https://github.com/HolyArrs/HolyArrs/issues/402), [@atocqueville](https://github.com/HolyArrs/HolyArrs/issues/413), [@levaib-git](https://github.com/HolyArrs/HolyArrs/issues/414), [@erichobson](https://github.com/HolyArrs/HolyArrs/issues/378), [@jorgytim](https://github.com/HolyArrs/HolyArrs/issues/379), [@michaeljmcauliffe-ctrl](https://github.com/HolyArrs/HolyArrs/issues/391), and to Nippo, 405 left hands, tekhop, Tharkys and GreyJoshy94 on Discord.

## 1.1.4

### Added

- Remove a request in any state, or clear all failed or finished ones. ([#365](https://github.com/HolyArrs/HolyArrs/issues/365))
- Friends' Plex watchlists are read again. ([#343](https://github.com/HolyArrs/HolyArrs/issues/343))

### Changed

- A folder's quality is a row on its card that shows the real value. ([#344](https://github.com/HolyArrs/HolyArrs/issues/344))
- Buttons, titles, switches and hints use one size across Settings, Explore and the Library.
- The image sizes in the README are the ones Docker Hub shows.

### Fixed

- An owner who set up with Plex, Jellyfin or Emby can make protected changes after signing in again. ([#364](https://github.com/HolyArrs/HolyArrs/issues/364))
- Setting a first password needs a fresh sign-in; an API key can no longer set one. ([#364](https://github.com/HolyArrs/HolyArrs/issues/364))
- Shows, movies and artists with an apostrophe in the name match their releases again. ([#369](https://github.com/HolyArrs/HolyArrs/issues/369))
- An episode airing later today no longer reads Yesterday for viewers ahead of the show's time zone. ([#368](https://github.com/HolyArrs/HolyArrs/issues/368))

### Thanks

Thanks to [@Nviviri](https://github.com/HolyArrs/HolyArrs/issues/369), who found the cause, and to roychassi and Lunim on Discord.

## 1.1.3

### Added

- Each Library folder can have its own quality. ([#344](https://github.com/HolyArrs/HolyArrs/issues/344))
- Import a library has Select all. ([#346](https://github.com/HolyArrs/HolyArrs/issues/346))

### Changed

- Library stats says "Unreadable files" and explains why.

### Fixed

- Skip sign-in at home: the password prompt has a way to a real sign-in. ([#353](https://github.com/HolyArrs/HolyArrs/issues/353))
- The size on the Library list drops when a smaller copy replaces a file. ([#347](https://github.com/HolyArrs/HolyArrs/issues/347))
- A show no longer picks up another show's picture, name or episodes. ([#342](https://github.com/HolyArrs/HolyArrs/issues/342))
- Shows from Sonarr with a wrong TMDB number import by their IMDb id or name. ([#339](https://github.com/HolyArrs/HolyArrs/issues/339))
- A season's Next date matches its episode in every time zone. ([#355](https://github.com/HolyArrs/HolyArrs/issues/355))
- A season counts every episode that has a file, and an episode with a file never says Not out yet. ([#358](https://github.com/HolyArrs/HolyArrs/issues/358))
- Undo this import counts only what that import added. ([#349](https://github.com/HolyArrs/HolyArrs/issues/349))
- Downloads names the same person in the list and the side pane. ([#350](https://github.com/HolyArrs/HolyArrs/issues/350))
- A toast over an open sheet stays readable. ([#351](https://github.com/HolyArrs/HolyArrs/issues/351))
- Sort & filter on the Library works in Safari. ([#340](https://github.com/HolyArrs/HolyArrs/issues/340))
- More toast and History lines show in your language. ([#352](https://github.com/HolyArrs/HolyArrs/issues/352))
- The request sheet turns off seasons that are already fully in the Library. ([#360](https://github.com/HolyArrs/HolyArrs/issues/360))

### Thanks

Thanks to [@zaldev](https://github.com/HolyArrs/HolyArrs/issues/339), [@ArBohe](https://github.com/HolyArrs/HolyArrs/issues/340), [@stormbyte](https://github.com/HolyArrs/HolyArrs/issues/358), [@johngully](https://github.com/HolyArrs/HolyArrs/issues/360), Lunim, Killjoy.69 and Bastien on Discord, and u/Agreeable_Mirror2257 on Reddit.

## 1.1.2

### Changed

- The image is smaller to download: about 16.1 MB, down from 18.6 MB.

### Fixed

- Members can request seasons of a show that is already in the Library. ([#338](https://github.com/HolyArrs/HolyArrs/issues/338))

### Thanks

Thanks to [@johngully](https://github.com/HolyArrs/HolyArrs/issues/338) for the report.

## 1.1.1

### Added

- Knaben, TorrentsCSV, SubsPlease and IPTorrents work without Prowlarr. ([#289](https://github.com/HolyArrs/HolyArrs/issues/289))
- Ask for shows in 4K, and pick a quality when you ask. ([#293](https://github.com/HolyArrs/HolyArrs/issues/293)) ([#335](https://github.com/HolyArrs/HolyArrs/issues/335))
- Profilarr can send its formats, profiles and settings to HolyArrs. ([#279](https://github.com/HolyArrs/HolyArrs/issues/279))
- Leftover files show up, and you can match them to episodes. ([#284](https://github.com/HolyArrs/HolyArrs/issues/284))
- Import a library has the Library's four views and big posters. ([#324](https://github.com/HolyArrs/HolyArrs/issues/324))
- Library stats sits in the Library menu. ([#321](https://github.com/HolyArrs/HolyArrs/issues/321))
- qBittorrent: category after import, others' torrents left alone, subtitles come along. ([#292](https://github.com/HolyArrs/HolyArrs/issues/292))
- Old-app formats come over with exact scores; tags pick each title's Sources. ([#291](https://github.com/HolyArrs/HolyArrs/issues/291))
- Set the listen port with HOLYARRS_PORT or HOLYARRS_ADDR. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))

### Fixed

- People from Seerr keep their Plex, Jellyfin or Emby sign-in. ([#334](https://github.com/HolyArrs/HolyArrs/issues/334))
- Import members reads people from Plex again. ([#341](https://github.com/HolyArrs/HolyArrs/issues/341))
- Requests from Seerr show real names, years and posters. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- An approval that adds nothing says why. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Posters view stays light in big libraries, Safari too. ([#328](https://github.com/HolyArrs/HolyArrs/issues/328))
- Rename files no longer reads every file first. ([#332](https://github.com/HolyArrs/HolyArrs/issues/332))
- Episodes count as missing only after they air. ([#320](https://github.com/HolyArrs/HolyArrs/issues/320))
- Movies under a translated name import; by-hand import can replace files. ([#308](https://github.com/HolyArrs/HolyArrs/issues/308))
- Downloads left on a removed Downloader re-link, or can be removed. ([#309](https://github.com/HolyArrs/HolyArrs/issues/309))
- A grab that never reaches a Downloader says so, never Sent. ([#310](https://github.com/HolyArrs/HolyArrs/issues/310))
- SABnzbd downloads import with the episodes they were grabbed for. ([#312](https://github.com/HolyArrs/HolyArrs/issues/312))
- A path pair with the same folder twice gets a note. ([#265](https://github.com/HolyArrs/HolyArrs/issues/265))
- A torrent the client already holds is followed when picked. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- A refused import shows why and offers Import files by hand. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Downloads keeps its bar and tabs while the list loads. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Season packs are found, likely fakes skipped, stuck choices replaceable. ([#307](https://github.com/HolyArrs/HolyArrs/issues/307))
- Feed checks grab date-named daily episodes and say what they skip. ([#314](https://github.com/HolyArrs/HolyArrs/issues/314))
- A failed Source test stays failed after a reload. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Backup alerts stop once backups are off. ([#318](https://github.com/HolyArrs/HolyArrs/issues/318))
- Metadata set to Off raises no alerts. ([#326](https://github.com/HolyArrs/HolyArrs/issues/326))
- A slow metadata server reads as slow, not down. ([#325](https://github.com/HolyArrs/HolyArrs/issues/325))
- Folders HolyArrs can't see come over as wanted, or stay behind. ([#238](https://github.com/HolyArrs/HolyArrs/issues/238))
- Confirming your password goes on with the import. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Settings tabs wrap on phones instead of hiding. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- The sign-in language button is bigger on touch screens. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Long toasts wrap instead of being cut off. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))
- Reworded hints are updated in all 44 languages. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))

### Changed

- Subtitle sites and subtitle searching start turned on. ([#322](https://github.com/HolyArrs/HolyArrs/issues/322))

### Thanks

Thanks to everyone who reported, tested and asked for these: [@eddoww](https://github.com/HolyArrs/HolyArrs/issues/289), [@JulianAtkins](https://github.com/HolyArrs/HolyArrs/issues/318), [@stormbyte](https://github.com/HolyArrs/HolyArrs/issues/284), GreyJoshy94 on Discord, [@mandopatriot](https://github.com/HolyArrs/HolyArrs/issues/279), [@mimedo](https://github.com/HolyArrs/HolyArrs/issues/291#issuecomment-6816138650), [@danielbaercgn](https://github.com/HolyArrs/HolyArrs/issues/308), [@stevelucky](https://github.com/HolyArrs/HolyArrs/issues/309), [@Nviviri](https://github.com/HolyArrs/HolyArrs/issues/314), [@zhu327](https://github.com/HolyArrs/HolyArrs/issues/325#issuecomment-6854023071), [@nevpeek](https://github.com/HolyArrs/HolyArrs/issues/324), [@p5y6ry52pt-hue](https://github.com/HolyArrs/HolyArrs/issues/328), [@sparecycles-dev](https://github.com/HolyArrs/HolyArrs/issues/332), Lunim, Mr_Mennens_Tech, roychassi and tekhop on Discord, and u/Blegrand15 on Reddit.

## 1.1.0

### Added

- HolyArrs speaks 44 languages, right-to-left included. ([#280](https://github.com/HolyArrs/HolyArrs/issues/280))
- aria2 works as a Downloader for torrents and magnets. ([#233](https://github.com/HolyArrs/HolyArrs/issues/233))
- Alerts reach Telegram, ntfy, Gotify, Pushover or a webhook. ([#151](https://github.com/HolyArrs/HolyArrs/issues/151)) ([#203](https://github.com/HolyArrs/HolyArrs/issues/203))
- Pulsarr and Plex friends' watchlists can become requests. ([#200](https://github.com/HolyArrs/HolyArrs/issues/200))
- Hide titles and genres you pick from Explore and search. ([#121](https://github.com/HolyArrs/HolyArrs/issues/121))
- Titles and synopses show in each person's language. ([#270](https://github.com/HolyArrs/HolyArrs/issues/270))
- Pick a show's episode order: aired, DVD or original. ([#204](https://github.com/HolyArrs/HolyArrs/issues/204))
- A Library stats page shows file types and who watched what. ([#214](https://github.com/HolyArrs/HolyArrs/issues/214))
- Change a Library folder's path without importing again. ([#275](https://github.com/HolyArrs/HolyArrs/issues/275))
- Library and Calendar views follow you to every device. ([#273](https://github.com/HolyArrs/HolyArrs/issues/273))
- Library import shows posters while it scans. ([#305](https://github.com/HolyArrs/HolyArrs/issues/305))
- Season packs download a few episodes at a time, in order. ([#193](https://github.com/HolyArrs/HolyArrs/issues/193))
- Remove torrents after seeding, with an optional dead torrent rule. ([#196](https://github.com/HolyArrs/HolyArrs/issues/196))
- Search follows each Version's audio languages and reads 18 more. ([#202](https://github.com/HolyArrs/HolyArrs/issues/202))
- Sources can be turned off if you add downloads by hand. ([#278](https://github.com/HolyArrs/HolyArrs/issues/278))
- Skip sign-in on your home network or listed addresses. ([#262](https://github.com/HolyArrs/HolyArrs/issues/262))
- Run without the HolyArrs metadata server. ([#206](https://github.com/HolyArrs/HolyArrs/issues/206))
- Use your own metadata keys or server. ([#222](https://github.com/HolyArrs/HolyArrs/issues/222))
- Backups can be turned off. ([#261](https://github.com/HolyArrs/HolyArrs/issues/261))
- The qBittorrent step takes an API key or a user name. ([#260](https://github.com/HolyArrs/HolyArrs/issues/260))
- A smaller download, even with 44 languages. ([#281](https://github.com/HolyArrs/HolyArrs/issues/281))
- An experimental native Synology package is attached to this release. ([#294](https://github.com/HolyArrs/HolyArrs/issues/294))
- Three more subtitle sites: YIFY Subtitles, TVsubtitles and BSPlayer. ([#290](https://github.com/HolyArrs/HolyArrs/issues/290))
- Translate subtitles with your own AI key. ([#218](https://github.com/HolyArrs/HolyArrs/issues/218))

### Fixed

- Tapping Explore on a phone no longer opens the keyboard. ([#282](https://github.com/HolyArrs/HolyArrs/issues/282))
- Clearly named episode files import. ([#272](https://github.com/HolyArrs/HolyArrs/issues/272))
- A second movie copy by quality imports. ([#274](https://github.com/HolyArrs/HolyArrs/issues/274))
- Music releases with disc counts in the name are read right. ([#269](https://github.com/HolyArrs/HolyArrs/issues/269))
- Adding a show links the files already in its folder. ([#298](https://github.com/HolyArrs/HolyArrs/issues/298))
- Shows added from TVMaze work. ([#296](https://github.com/HolyArrs/HolyArrs/issues/296))
- TVMaze posters load. ([#297](https://github.com/HolyArrs/HolyArrs/issues/297))
- Big Library imports, 2,700+ folders, show their results. ([#306](https://github.com/HolyArrs/HolyArrs/issues/306))
- RAR releases with a Sample folder are no longer called fake. ([#249](https://github.com/HolyArrs/HolyArrs/issues/249))
- Downloads let go once another app took the files. ([#257](https://github.com/HolyArrs/HolyArrs/issues/257))
- Failed Usenet clears after import are tried again. ([#276](https://github.com/HolyArrs/HolyArrs/issues/276))
- A by-hand move says copied when the file was copied. ([#277](https://github.com/HolyArrs/HolyArrs/issues/277))
- Searches drop apostrophes, so "Schitt's Creek" finds releases. ([#271](https://github.com/HolyArrs/HolyArrs/issues/271))
- A search with no title never reaches a Source. ([#307](https://github.com/HolyArrs/HolyArrs/issues/307))
- Key kit and backup downloads explain a missing password. ([#283](https://github.com/HolyArrs/HolyArrs/issues/283))
- Placeholders and turned-off controls are easier to read. ([#300](https://github.com/HolyArrs/HolyArrs/issues/300))
- Settings pages no longer squeeze their columns. ([#304](https://github.com/HolyArrs/HolyArrs/issues/304))
- Settings search no longer crashes. ([#268](https://github.com/HolyArrs/HolyArrs/issues/268))
- Subtitles stop looking for titles removed from the Library. ([#285](https://github.com/HolyArrs/HolyArrs/issues/285))

### Changed

- Big rTorrent seedboxes get much lighter background reads. ([#266](https://github.com/HolyArrs/HolyArrs/issues/266))

### Docs

- The install guide starts with one /data folder. ([#264](https://github.com/HolyArrs/HolyArrs/issues/264))
- Proxy variables and why HolyArrs ignores them. ([#267](https://github.com/HolyArrs/HolyArrs/issues/267))

## 1.0.19

### Added

- rTorrent and ruTorrent work as a Downloader, seedboxes too. ([#199](https://github.com/HolyArrs/HolyArrs/issues/199))

### Fixed

- Finished Usenet downloads move into the Library, and copies write each file once. ([#240](https://github.com/HolyArrs/HolyArrs/issues/240))
- Downloads tabs count every torrent, and Show more works under each filter. ([#245](https://github.com/HolyArrs/HolyArrs/issues/245))
- Free space on Downloads matches what qBittorrent and SABnzbd report. ([#246](https://github.com/HolyArrs/HolyArrs/issues/246))
- A shared SABnzbd no longer asks you to match other apps' downloads. ([#248](https://github.com/HolyArrs/HolyArrs/issues/248))

## 1.0.18

### Added

- A Minimal look with small posters and no big photos or autoplay. ([#119](https://github.com/HolyArrs/HolyArrs/issues/119))

### Fixed

- Anime that TMDB keeps as one long season gets its second half too. ([#234](https://github.com/HolyArrs/HolyArrs/issues/234))
- Grabs from sites behind Cloudflare, like NZBFinder, go through. ([#231](https://github.com/HolyArrs/HolyArrs/issues/231))
- A Library folder can be removed once no title uses it. ([#235](https://github.com/HolyArrs/HolyArrs/issues/235))
- Changing good enough on a quality set re-checks your Library. ([#236](https://github.com/HolyArrs/HolyArrs/issues/236))
- The Home downloads card counts torrents your old apps added. ([#237](https://github.com/HolyArrs/HolyArrs/issues/237))
- Importing from old apps checks folder paths and brings over wanted titles. ([#238](https://github.com/HolyArrs/HolyArrs/issues/238))
- Rescan links files in a show's folder by season and episode. ([#241](https://github.com/HolyArrs/HolyArrs/issues/241))
- An empty Library shows the right add button on each page. ([#208](https://github.com/HolyArrs/HolyArrs/issues/208))

## 1.0.17

### Added

- The Library sorts by Score, and shows each title's score while you do. ([#139](https://github.com/HolyArrs/HolyArrs/issues/139))

## 1.0.16

### Added

- Pick rules can score a release by its size, and TRaSH Guides size entries now sync. ([#201](https://github.com/HolyArrs/HolyArrs/issues/201))

### Fixed

- Importing two copies of the same app, like two Sonarrs, keeps both instead of replacing the first. ([#165](https://github.com/HolyArrs/HolyArrs/issues/165))

### Docs

- A new page lists every outside address HolyArrs contacts, what for, and how to turn it off or point it elsewhere. ([#222](https://github.com/HolyArrs/HolyArrs/issues/222))

## 1.0.15

### Added

- Library folders can mark copying as expected, so a setup without hardlinks stops asking for attention. ([#223](https://github.com/HolyArrs/HolyArrs/issues/223))

### Fixed

- Grabs from Newznab sites like NZBgeek keep the site's own download key. ([#216](https://github.com/HolyArrs/HolyArrs/issues/216))
- Sources send a HolyArrs User-Agent, so sites behind Cloudflare stop blocking searches. ([#209](https://github.com/HolyArrs/HolyArrs/issues/209))
- Torrents from magnet-only indexers through Prowlarr or Jackett reach the downloader as magnets. ([#194](https://github.com/HolyArrs/HolyArrs/issues/194))
- The Docker Compose example uses a lowercase project name, so it starts. ([#195](https://github.com/HolyArrs/HolyArrs/issues/195))

## 1.0.14

### Fixed

- Sources imported from Prowlarr get Prowlarr's API key, so they search instead of failing with 401. ([#221](https://github.com/HolyArrs/HolyArrs/issues/221))

## 1.0.13

### Fixed

- The Settings search box reads as an action in every language, for example "Cerca nelle impostazioni" in Italian.
- Card labels such as New movie, New show, New season and New episodes are translated in all 16 languages.
- Italian reads more naturally: word order and many literal translations fixed.

## 1.0.12

### Fixed

- Importing from other apps no longer stops with "the plan changed since its dry run". ([#205](https://github.com/HolyArrs/HolyArrs/issues/205))
- A download finishes when the same file is already in place, for example after Sonarr or Radarr got there first. ([#207](https://github.com/HolyArrs/HolyArrs/issues/207))
- The poster wall shows trending movies while your Library has no posters yet. ([#215](https://github.com/HolyArrs/HolyArrs/issues/215))

## 1.0.11

### Added

- HolyArrs now speaks 16 languages, the same as HolyArrs.com and the docs. Italian, Dutch, Polish and Turkish are new.
- More server messages show in your language: import results, History rows and Music row captions.

### Fixed

- Deleting a title never asks you to type its name; deleted files always go to the holding folder. ([#187](https://github.com/HolyArrs/HolyArrs/issues/187))

## 1.0.10

### Added

- Titles on a Plex watchlist become requests. The owner can turn it on for everyone who signs in with Plex. ([#30](https://github.com/HolyArrs/HolyArrs/issues/30))
- Each downloader can use its own category for movies, shows and music. ([#184](https://github.com/HolyArrs/HolyArrs/issues/184))

### Fixed

- A new install no longer logs "Metadata server is down" while Explore fills in. ([#191](https://github.com/HolyArrs/HolyArrs/issues/191))

## 1.0.9

### Added

- Library > Add > Import from a folder opens the page to match a title by hand. ([#183](https://github.com/HolyArrs/HolyArrs/issues/183))

### Fixed

- A Source that searches through Prowlarr or Jackett says when that app isn't answering. ([#179](https://github.com/HolyArrs/HolyArrs/issues/179))
- Sources from Prowlarr and Jackett read the right feed address. ([#180](https://github.com/HolyArrs/HolyArrs/issues/180))
- Settings > Subtitles no longer shows "404 page not found". ([#182](https://github.com/HolyArrs/HolyArrs/issues/182))
- Files a scan saved before the episodes were known can now be imported by hand. ([#185](https://github.com/HolyArrs/HolyArrs/issues/185))
- Home hides the Requests box while Requests is turned off. ([#186](https://github.com/HolyArrs/HolyArrs/issues/186))
- Deleting a title asks you to type its name only when the files go for good. ([#187](https://github.com/HolyArrs/HolyArrs/issues/187))
- Importing a large Lidarr library works. ([#188](https://github.com/HolyArrs/HolyArrs/issues/188))
- Drop-down lists are readable in dark mode. ([#190](https://github.com/HolyArrs/HolyArrs/issues/190))

## 1.0.8

### Added

- HolyArrs now speaks 12 languages; pick yours in Settings or on the sign-in screen. ([#106](https://github.com/HolyArrs/HolyArrs/issues/106))

### Changed

- "Move from other apps" is now "Import from other apps". Your files stay where they are.

## 1.0.7

### Added

- Pick rules can take their release scores from TRaSH Guides, and sync them again later without duplicates. ([#172](https://github.com/HolyArrs/HolyArrs/issues/172))

### Fixed

- Opening HolyArrs by a name it won't save on now shows how to allow that name, on every page, before you try to save. ([#178](https://github.com/HolyArrs/HolyArrs/issues/178))

## 1.0.6

### Added

- Moving over brings the quality Sonarr and Radarr recorded for each file. Already moved? Read the old app again and move again. ([#174](https://github.com/HolyArrs/HolyArrs/issues/174))

### Fixed

- The last step before a move now says your files stay where they are. ([#176](https://github.com/HolyArrs/HolyArrs/issues/176))
- A refused or unreachable metadata server is logged once every few minutes, not once per row. ([#175](https://github.com/HolyArrs/HolyArrs/issues/175))

## 1.0.5

### Fixed

- Movies moved over from Radarr keep their real quality: `WEBDL-1080p` and `Bluray-720p` names are read right. ([#171](https://github.com/HolyArrs/HolyArrs/issues/171))
- Words in titles, like "Charlotte's Web" or "Cam", are no longer read as quality. ([#171](https://github.com/HolyArrs/HolyArrs/issues/171))
- Episodes moved over from Sonarr with no quality in their names are judged by the file's own resolution, so they stop asking for a better copy. ([#171](https://github.com/HolyArrs/HolyArrs/issues/171))
- Libraries moved over before this version are checked again once after the update. ([#171](https://github.com/HolyArrs/HolyArrs/issues/171))

## 1.0.4

### Changed

- Build tools updated to clear a reported advisory; nothing in the app itself changes. ([#169](https://github.com/HolyArrs/HolyArrs/issues/169))

## 1.0.3

### Added

- Docker images are signed, with a build record and a contents list you can check yourself. ([#166](https://github.com/HolyArrs/HolyArrs/issues/166))

### Fixed

- Requests ready check no longer keeps retrying and using a CPU core on a large library. ([#168](https://github.com/HolyArrs/HolyArrs/issues/168))
- Security: updates the SSO sign-in library to fix a denial-of-service hole (CVE-2026-116587). ([#167](https://github.com/HolyArrs/HolyArrs/issues/167))

## 1.0.2

### Changed

- The metadata server's address is now `api.holyarrs.com`. The old one keeps working. ([#164](https://github.com/HolyArrs/HolyArrs/issues/164))

### Fixed

- First-run setup can be read in light mode. ([#161](https://github.com/HolyArrs/HolyArrs/issues/161))
- An install the metadata server no longer knows gets a new key by itself. ([#162](https://github.com/HolyArrs/HolyArrs/issues/162))
- Moving over: the screens now say your media files are never moved. ([#163](https://github.com/HolyArrs/HolyArrs/issues/163))

## 1.0.1

### Added

- Libraries and downloads made of symlinks work when you set `HOLYARRS_FOLLOW_LINKS=1`. Linked files are never read in full or copied. ([#158](https://github.com/HolyArrs/HolyArrs/issues/158))

### Fixed

- Setup no longer ends on an error page after moving over two downloaders of the same kind. ([#160](https://github.com/HolyArrs/HolyArrs/issues/160))
- A Newznab or Torznab Source works with just the site address, and its key field says **API key**. ([#159](https://github.com/HolyArrs/HolyArrs/issues/159))

## 1.0.0

First release. HolyArrs runs movies, shows and music requests, downloads and your library in one app.

### Explore and search

- A start page shows what's new, what's downloading and what needs you.
- Browse movies, shows and music like a streaming app (music rows are still being built). Pick a genre for its own rows, or hover a title for a quick look.
- Explore builds rows from your library and what your family and friends request. It all happens on your server.
- Popular page with the top new shows and movies, what's trending and what's coming soon, plus a Music tab with this week's biggest albums and tracks.
- Trailers play on cards and title pages and start fast.
- Search finds movies, shows, artists, albums and people as you type. You can also search only what you already have.
- Describe a title in your own words ("that space movie with the robot from 2014") and get the right one.

### Movies

- One page per movie with ratings, the trailer, details and what's already on disk, with a request button.
- Choose when a movie counts as out (announced, in theaters, digital or disc). HolyArrs starts looking from then, plus extra days if you want.
- Add a TMDB list and HolyArrs adds its movies and shows for you.
- Open an actor or director and request the movies you're missing.
- Remove a whole movie series in one step, after you review it. Files stay on disk unless you choose to delete them too.
- Keep HD, 4K, a dub or a director's cut of one title, each in its own folder.

### Shows

- One page per show with every season and episode, ratings and a request button.
- Keep only the seasons and episodes you want up to date, and choose which episode order a show follows.
- Long-running anime numbered straight through, like episode 1090, lands on the right season and episode.

### Music

- Artist pages with albums, top tracks, music videos and a follow button. Album pages list every track.
- Ask for an album from the same place you ask for a movie or show.
- A lossless album is never replaced by a worse copy.

### Requests

- Ask for a movie, a show or an album from one page.
- Approve only the seasons, episodes, albums or songs you want, or turn a request down with an optional reason. Undo any slip.
- Watch a request move from searching to downloading to importing as it happens.
- Get an alert when a request is approved, turned down or ready.
- Want 4K? It arrives as a second version of the same movie and you approve it on its own.
- Set a weekly request limit for each person.
- Report bad audio, wrong subtitles or a broken file.
- Follow a show, artist or upcoming movie and hear when something new reaches your library. Following never makes a request.

### Finding releases

- Add a source once and it serves movies, shows and music. HolyArrs watches it for new releases.
- Keep your Jackett or Prowlarr. HolyArrs finds it, checks your key once and adds every indexer as a source.
- Pick the quality, languages and file sizes you want for each title. Favor or rule out HDR, Atmos, release groups or words in the name. HolyArrs swaps in better copies until it's good enough.
- Hold a release for a set time so a better copy that shows up in the meantime gets picked.
- See why each release won or lost. Releases HolyArrs turned down are listed too, and you can clear them to try again.
- Fake releases and malware are blocked: posted before the title came out, too small, or carrying a file like .exe or .lnk.

### Downloads

- Keep the downloader you already run: qBittorrent, SABnzbd, NZBGet, Transmission or Deluge.
- Tag titles to choose which downloader or source they use.
- See every download on one page and set seeding rules for each qBittorrent torrent.
- A download with no progress for 6 hours is marked stalled. After 24 hours HolyArrs grabs the next best release. You can change both.
- RAR, 7z and zip archives are unpacked and imported on their own.
- Finished files are hardlinked so they don't take space twice. Library folders warns you first when a folder can't.
- Map a downloader's folder to the one HolyArrs sees, as in Docker.
- Once a Usenet download is in your library, HolyArrs clears it from SABnzbd or NZBGet.

### Library

- Your movies, shows and music on one page with posters, filters and search.
- Movies, shows and music each get their own folders. Move titles between folders later.
- Point HolyArrs at the folders you already have. Nothing is moved or renamed.
- Choose how files and folders are named and preview every change before anything is renamed.
- Select a batch of titles and change their quality or folder, search for them or remove them in one go.
- Search for everything you're still waiting on at once.
- Import a download by hand when HolyArrs couldn't match it.
- Deleted files wait in a holding folder for 7 days by default, so you can get them back.
- See why anything happened: every search, pick, download, import, rename and delete, with the reason.
- A calendar shows upcoming episodes, movies and albums as cards or a list.
- Plex, Jellyfin and Emby hear about every file HolyArrs adds, renames or removes, so new titles show up without a manual scan.

### Accounts

- Sign in with a Plex or Jellyfin account. Import the people already on your server, or let them join on first sign-in.
- Single sign-on through a login service you already run, like Authentik or Authelia.
- Two-factor sign-in with an authenticator app.
- Invite family and friends. If someone forgets a password, you set a new one for them.
- Kid accounts only see and ask for titles at or under the age limit you set. Restricted Plex and Jellyfin accounts join as kids.
- On a shared TV or tablet, the sign-in page remembers who used it, so switching person is a tap and a password.
- Movie and show artwork fills the screen behind the sign-in panel.
- Each person gets their own account page for their password, two-factor sign-in, profile picture, alerts, follows and signed-in devices.
- Skip sign-in on the home networks you list. Everywhere else still asks.

### Settings and alerts

- Search every setting by typing a word.
- Every setting has a clear name, a sensible default and a one-line explanation.
- Get alerts on Discord or by email.
- Turn off Movies, Shows, Music or Requests and they disappear from view. Turn them back on anytime.
- An API for your scripts and other apps. Each key gets only the access you give it.

### Status and updates

- Health checks for library folders, free space, sources, downloaders, media servers and backups, plus a heads-up when an update is out.
- Download a log you can post for help, with keys and passwords already hidden. See every timed job and run any of them now.
- HolyArrs backs up your data before every update. Back up and restore any time from Settings.

### Moving over

- Bring your library and setup from Sonarr, Radarr, Lidarr, Prowlarr, Bazarr, Seerr or Overseerr. Try it first and undo it later. No file is moved or renamed.
- Seerr, Prowlarr, Bazarr, Unpackerr and Homepage's Sonarr widget keep working, because HolyArrs answers them at /sonarr and /radarr. This stays off until you turn it on.

### Install

- A step-by-step guide for Docker and common NAS boxes.
- A guided first run: pick movies, shows or music and choose your library folder.
- Run HolyArrs behind a reverse proxy at a path like /holyarrs.
- Works on your phone. Every page fits and works at phone width.
- The app download is about 15 MB.

### Privacy and security

- Metadata (titles, posters, cast, ratings, music details) works with no keys to set up.
- A plain page lists what HolyArrs sends to the metadata server. Your files and accounts stay on your server.
- Every page asks for a sign-in. Passwords are hashed with Argon2id and keys are kept in an AES-256-GCM vault.
- Sources on your home network stay blocked unless you allow them.
- Wrong passwords and codes are slowed down. Setting a new password stops that person's old keys and linked sign-ins.
- Server folders and file names stay hidden from anyone who doesn't manage the library. Only the owner can download a backup.
- Passkeys inside your source addresses are encrypted.

### Speed and size

- Pages open in under a second, and long scrolls through Explore stay smooth.
- HolyArrs idles under 250 MB with 5,000 movies and 50,000 episodes. On a box with about 2.5 GB of memory or less, it trims its own caches and background jobs.

### Not in 1.0

These are built or planned but are not part of this release.

- Connecting AI apps through MCP.
- Plex watchlists that turn into requests.
- Trakt lists and reviews.
- Alerts on Telegram, ntfy, Gotify, Pushover or a webhook.
- Subtitle sites and subtitle search.
- Sign in with Emby.
- Going back to the previous version in one click.
- Fixing a copy's edition by hand and protecting a copy from upgrades.
- Requesting a whole movie series at once.
- Sites with no feed of their own. Use Jackett or Prowlarr for those for now.
- Translations, starting with German.
- Built-in downloads, books and audiobooks, native phone apps and TV apps.

Features that are built but off can be turned on with the `HOLYARRS_FLAGS` setting, at your own risk. See [Held-back features](https://docs.HolyArrs.com/run/updates/#held-back-features) in the docs.
