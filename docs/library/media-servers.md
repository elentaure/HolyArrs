---
title: Media servers
description: Connect Plex, Jellyfin, Emby or Silo so new imports, renames and deletes show up without waiting for a full scan.
level: Setup
---

Make new movies, shows and music appear in Plex, Jellyfin, Emby or Silo right after import.

HolyArrs tells the server to look at a folder again after it imports, renames or deletes files there.

## Before you start

- You can open the server's address from the machine that runs HolyArrs.
- You have a Plex token, or an API key for Jellyfin or Emby (make one in the server under Dashboard, API keys). For Silo, see [Silo](#silo-preview).
- You know where the server sees your media folders. In Docker, that is the path inside the server's container.

## Add a media server

1. Open **Settings > Media servers**.
2. Select **Add a media server**.
3. Enter a **Name**. Each server needs its own, up to 80 characters.
4. Pick the **Kind**: Plex, Jellyfin, Emby or Silo. You cannot change it later.
5. Enter the **Address** with `http` or `https`, such as `http://192.168.1.10:32400` for Plex, `http://192.168.1.10:8096` for Jellyfin and Emby, or `http://192.168.1.10:8090` for Silo.
6. Paste the **Plex token**, or the **API key** for Jellyfin, Emby and Silo.
7. Select **Save**, then **Test** on the new card. You should see the library names (Plex), the server name and version (Jellyfin, Emby), or Silo and its version.

:::caution
If the server sees your files under another path, for example in another container, scans find nothing new. Set the path pair under [Paths](#paths).
:::

## Kodi

HolyArrs asks Kodi to scan each new folder and to clean out removed ones. The connection uses the user name and password of Kodi's web server (Kodi's **Settings > Services > Control**).

- **Watched**: with **Read watch history** on, HolyArrs reads what Kodi has played every 30 minutes. Kodi keeps one play count for the profile in use, not one per person, so it shows as one account. It counts in your Watched marks (the owner's), in **Watched by anyone** and in watched clean-up.
- **Marking watched (API)**: the owner can mark a movie or an episode with `PUT /api/v1/titles/{id}/watched`, for example `{"watched": true, "season": 1, "episode": 2}` (leave out `season` and `episode` for a movie, add `last_played` for an earlier time). HolyArrs writes it to Kodi within 30 minutes, and keeps trying while Kodi is off. A play Kodi saw after that time wins.
- Kodi stores times without a time zone, so run HolyArrs with the same time zone as the Kodi box (`TZ`).

## Silo (preview)

Silo is still before its first stable release, so its API may change. HolyArrs marks it as a preview: a Silo update can stop updates from working until HolyArrs catches up.

- **Address**: the one you open Silo's web app at (port `8090` in Silo's Docker file). Not its Jellyfin-compatible port (`8096`): that port is optional, and HolyArrs does not use it.
- **API key**: make a key in Silo with full access, with no scopes. HolyArrs starts scans, and Silo has no scope for that yet, so a scoped key is turned down. In the first-run wizard you can sign in with a Silo admin account instead: HolyArrs then makes a key named HolyArrs on Silo. A Silo profile with a PIN stops that; paste a key then.
- **Movies and shows only**: Silo has no music, so music folders are never sent.
- **Libraries**: movie and TV libraries can be picked and scanned. Mixed libraries are not listed, but their folders still get updates.
- **Docker and Unraid**: Silo's Unraid template mounts your media under its own path. Set the [path pair](#paths) to match.

People can [sign in with Silo](../users/sign-in.md#sign-in-with-silo-preview), and be linked to their Silo account. Silo also gets the [Open in Silo](#address-for-browsers) button and can [count libraries as owned](#count-libraries-as-owned).

- **Watched**: Silo's API has no list of what each account marked as watched, so HolyArrs counts the plays Silo recorded as finished. A title marked as watched by hand in Silo, without playing it to the end, does not count.

## Media servers from plugins

A plugin can connect HolyArrs to a media server it knows how to talk to. The plugin needs the **Act as a media server** access, which you allow on the **Plugins** page.

1. Install the plugin and allow its access on the **Plugins** page.
2. In **Settings > Media servers**, select **Add a media server** and pick **From a plugin** as the **Kind**.
3. Pick the **Plugin**. There is no address or key to type: the plugin talks to its server itself.
4. Select **Save**, then **Test**. You should see the server's name and version as the plugin gives them.

If no plugin is listed, none of your installed plugins can act as a media server yet; **Go to Add-ons** opens the Add-ons page.

- **Choices**: [Update it after](#update-it-after), [Paths](#paths) and [Send updates](#send-updates) work as for the other kinds. There is no address for browsers: the plugin gives the **Open in** link for each title itself, named after the server.
- **People**: the owner links people to their account on the server in **Settings > Users**. There is no sign-in with a plugin's server.
- **Watched**: with **Read watch history** on, HolyArrs reads it from the plugin. If a read comes back empty, or with under half the rows the last read kept, HolyArrs keeps the old rows and the card says why, so a plugin that broke never wipes what you watched.
- **Plugin stopped**: while the plugin isn't running, the card shows **plugin not running**, updates wait, and nothing read before is lost. Start the plugin again on the **Plugins** page.

## Choices

### Update it after

Pick which changes the server hears about: **An import**, **A rename**, **A delete**. All 3 are on for a new server. A delete counts only when files left the disk.

### Paths

Fill **HolyArrs path** and **Same folder on the server** only when the two see files under different paths. If HolyArrs sees `/movies` and the server sees `/media/movies`, enter `/movies` first and `/media/movies` second. Fill both or neither.

### Address for browsers

Jellyfin, Emby and Silo only. Enter the address people open the server at on their phone or computer, like `https://jellyfin.example.com`. Library title pages the server has then show an **Open in Jellyfin** (or **Open in Emby**, **Open in Silo**) button that opens the title in the server's web app, in a new tab. Only people who manage the Library see the button. Leave it empty for no button. Plex has no button.

### Plex labels

Plex only. Turn on **Label requested titles** and HolyArrs adds a label to every requested movie or show once it is in Plex. Use the label in Plex to filter, build a collection or share with someone.

- **Label** is the label text. It is `holyarrs` unless you type your own.
- **Also add the requester's name as a label** adds the name of each person who asked. People who were deleted are left out.
- **Label existing requested titles** labels what was requested before you turned this on. It takes a few minutes.

Labels already on a title in Plex stay.

### Count libraries as owned

Plex, Jellyfin, Emby and Silo, all the same way. On the server's card, select **Count libraries as owned**, switch on the movie and TV libraries to count, and select **Save**. Use it for libraries HolyArrs cannot manage: a debrid mount (zurg, Decypharr, rclone), `.strm` files, or a server on another machine.

HolyArrs reads every movie and show in those libraries, by the TMDB, TVDB and IMDb ids the server matched them to, right after you save and then every 30 minutes. HolyArrs does not need the files. Each title then:

- shows **On** and the server's name on Explore cards, title pages and search results, in place of the **Request** button,
- is not requested again: a request says it is already on the server, and **Request all** skips it,
- shows **Already on** and the server's name on Requests while an open request for it waits.

A show counts as owned as a whole for now. Asking for the whole show is turned down, but picked seasons and future seasons can still be asked for, since the server may lack them. A 4K request still goes through. People who manage the Library can still add their own copy.

A title the server no longer has stops counting at the next read. Switching a library off, switching the server off or removing it stops counting its titles. The card shows how many movies and shows the last read found, and when.

### Reach the local network

On by default, since media servers are almost always at home. Turn it off for a server on the internet. HolyArrs never calls cloud metadata addresses, whatever this says.

### Send updates

Turn it off to pause a server without removing it. The card shows **Off**.

The token or key is stored encrypted and never shown. Leave the box empty to keep it. After an address change, paste it again, so it never goes to a different server.

## ID files

Without help, a media server guesses which show or movie a folder holds from its name, and it can guess wrong: The Office (US) as the UK show, or a remake as the original. ID files tell it exactly. Turn them on in **Settings, Naming, Where files go, ID files for media servers**:

- **Plex (.plexmatch)**: each show folder gets a `.plexmatch` with the show's TMDB, IMDb and TheTVDB ids, its name and its year.
- **Jellyfin, Emby and Kodi (NFO)**: each show folder gets a `tvshow.nfo` and each movie folder a `movie.nfo` with the ids only. The server still fetches the plot, artwork and episodes itself.
- **Both**: all of these.

They are written for every title when you turn them on, then again after an import, a move, an adopt, or a change of a title's ids. Turning them off leaves the files as they are.

- A `.plexmatch` already in the folder is replaced, including the stale ones Sonarr left, unless it has the line `# holyarrs: off`.
- An NFO that HolyArrs did not write is never replaced. Delete the first comment line in one HolyArrs wrote to keep it as your own.
- Movies get no `.plexmatch`: Plex documents it for shows only. Movies sharing a folder, flat Library folders and look-only folders get no ID files.

## Check that it works

The card shows the last check or the last error. Each update also lands in [History](../downloads/history.md) as **Told the media server about it** or **Could not reach the media server**, with the reason. [Health checks](../run/health.md) lists each server and its state.

## If it does not work

| Message or symptom | Fix |
|---|---|
| "the server turned down the token" | Select **Change** and paste a new token or key |
| "the server did not answer" | Check the address and port, and that HolyArrs can reach that machine |
| "the server is on the local network, which it may not reach" | Turn on **Reach the local network** |
| "the server has no movie, TV or music library" | Add a library in Plex, then test again |
| "type the token again when the server address changes" | Paste the token again and save |
| "give both sides of the path map, or neither" | Fill both path boxes, or clear both |
| "the browser address must be an http or https link with a host" | Enter the full address with `http://` or `https://` |
| No Open in button on a title page | The server lacks that title, or its address for browsers is empty, or the server did not answer |
| A title on the server does not show as owned | The server has no TMDB, TVDB or IMDb id for it (fix the match on the server), or its library is not counted as owned, or the next read has not run yet |
| "only Plex, Jellyfin, Emby and Silo libraries can count as owned" | Kodi and Navidrome servers are only told to look again; they cannot count as owned |
| The server scans, but nothing new shows | The paths differ. Set the path pair |
| "Another app answered" when testing Silo | The address points at Silo's Jellyfin-compatible port. Use the port of Silo's web app |
| "Key or password refused" when testing Silo | The key is scoped or not an admin's. Make a full-access key |

## For experts

<details class="ha-more"><summary>How updates are sent</summary>

HolyArrs waits 10 s and gathers every changed folder before it sends, so renaming a whole show is one update.

| Server | What HolyArrs sends |
|---|---|
| Plex | Finds the movie, TV or music library that holds the folder and scans that folder only. If none holds it, scans every library of that type |
| Jellyfin | A refresh of each show or album in the changed folders. Movies, a new show or album, or a delete refresh only the library that holds the folder. A folder in no library refreshes every library |
| Emby | The list of created, changed or deleted folders |
| Silo | One scan per changed folder. For a deleted folder, the folder that held it |

A request to a server times out after 20 s, and **Test** after 30 s.

</details>

<details class="ha-more"><summary>How owned libraries are read</summary>

The **Owned titles read** job runs every 30 minutes, one whole pass per server. A server that fails keeps what its last whole pass found.

| Server | What HolyArrs reads |
|---|---|
| Plex | `/library/sections/{id}/all?includeGuids=1`, a page of 500 at a time, with the ids in each item's Guid tags (and an old agent's guid) |
| Jellyfin, Emby | `/Items?ParentId={library}&Recursive=true&Fields=ProviderIds`, a page of 500 at a time |
| Silo | `/api/v2/admin/catalog/items?library_id={library}&type=movie` (or `series`), a page of 200 at a time |

Only the ids are kept, never titles or files. Titles matched by an agent without TMDB, TVDB or IMDb ids (such as AniDB-only anime agents) do not count.

</details>

## Related

- [Library folders](folders.md)
- [Folders and hardlinks](../start/folders.md)
- [Health checks](../run/health.md)
