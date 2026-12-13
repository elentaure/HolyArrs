---
title: Outside addresses
description: Every outside address HolyArrs contacts on its own, what for, and how to turn each off or point it elsewhere.
level: Expert
sidebar: { order: 10 }
---

This page lists every outside address HolyArrs contacts on its own. Use it to set up a firewall that blocks outgoing traffic by default.

Your own services are not listed: Sources, Downloaders, media servers, alert apps, subtitle sites, single sign-on providers and old apps you import from. HolyArrs contacts those only at the address you set.

Every address below uses HTTPS on port 443. HolyArrs also needs DNS.

HolyArrs connects to these directly. It ignores `HTTP_PROXY`, `HTTPS_PROXY` and `ALL_PROXY`. See [Proxy variables](../reference/env-vars.md#proxy-variables).

## Fake-IP proxies

Clash and Surge in fake-IP mode answer names with 198.18.x.x addresses. HolyArrs refuses those and tells you which address to put on the direct list.

If an address only works through the proxy, set `HOLYARRS_ALLOW_FAKEIP=1` and restart. It covers the built-in detail, picture and update addresses on this page, on port 443. It does not cover the services you add yourself.

Trailers, Trakt, TRaSH Guides, Plex sign-in, Plex watchlists and MDBList public links need no setting: they already accept fake addresses.

If your proxy hands out another range, set `HOLYARRS_FAKEIP_RANGES` to it instead, for example `100.64.0.0/10`, and restart. That turns the same exception on for your range and 198.18.x.x. Separate several with commas. Each one must be a network address (`100.64.0.0/10`, not `100.64.0.1/10`) inside `100.64.0.0/10`, `198.18.0.0/15`, `240.0.0.0/4` or `fc00::/7`. Anything else is left out, and the log says so at start.

## The metadata server

| Address | `api.holyarrs.com` |
|---|---|
| What for | Title, show and music lookups, charts, trailer lists, ratings, Wikipedia details, anime episode maps, extra artwork, the **Public address** check (the server answers with the address your install comes from and stores nothing; asked without the install token while the Status page shows the card, and every few minutes when it is set to warn), and TMDB lookups unless you set your own TMDB key |
| When | On first start (to get an install token), then whenever a page or job looks something up |
| Turn off | Pick **Your own keys** or **Off** under **Where details come from** in **Settings > Metadata** (or set `HOLYARRS_METADATA_MODE`). Nothing is sent to it then, unless you tick extras under Your own keys. See [By choice](#by-choice) |
| Point elsewhere | `HOLYARRS_METADATA_URL`. Restart after changing |

`holyarrs-api.coderluii.dev` is the server's old address. HolyArrs still loads pictures saved under it, but only while `HOLYARRS_METADATA_URL` is unset. It answers until version 2.

What the install sends is listed in [Metadata](../library/metadata.md#for-experts). To leave your install out of the install count, turn off **Count this install** in **Settings > This app**.

## Other addresses

| Address | What for | When | Turn off or change |
|---|---|---|---|
| `image.tmdb.org` | Posters and backdrops | When a picture is first saved, and to keep saved ones fresh | Always on. If it cannot be reached, the picture comes through the metadata server |
| `api.themoviedb.org` | Movie, show, people and Explore lookups, and TMDB lists | Only with `HOLYARRS_TMDB_KEY` set, or while the metadata server is down if a TMDB key is saved in **Settings > Metadata** | Unset the key to use the metadata server instead |
| `www.youtube.com` | Reads a trailer's video address. Downloads nothing, never signs in | Trailer lookup rounds, every 5 min | Turn off **Play trailers by themselves** in **Settings > Appearance** |
| `*.googlevideo.com` | Passes a trailer stream through to your browser, without storing it | Only when the browser cannot play the stream itself, or needs it for sound | Same switch as above |
| `updates.holyarrs.com` (`v1/manifest.json` and `.minisig`), then `api.github.com` and `github.com` | Update check: the signed list of HolyArrs releases. GitHub releases stay the fallback for the update notice and hold the program files | Once a day by default | Turn off **Tell me about new versions** on the **Status** page, or set `HOLYARRS_UPDATE_CHECK=off`. See [Updates](updates.md#turn-the-check-off) |
| The public trackers named in a torrent (its `udp://` announce addresses) | Seeder check: asks how many seeders a torrent really has. Sends only the torrent's info hash | Each search with torrent Releases, from your own address unless `HOLYARRS_SCRAPE_RELAY` sends it through a relay | Set `HOLYARRS_TRACKER_CHECK=off`. See [env vars](../reference/env-vars.md#tracker-checks) |
| `api.github.com`, `raw.githubusercontent.com` | TRaSH Guides profiles | Only when you pick or sync a TRaSH Guides profile | Do not use [TRaSH Guides scores](../library/trash-guides.md) |
| `plex.tv`, `app.plex.tv` | Sign in with Plex | Only when someone signs in with Plex | Do not use Plex sign-in |
| `discover.provider.plex.tv` | Plex watchlists | Only when [Plex watchlists](../requests/settings.md#plex-watchlists) are on | Turn Plex watchlists off |
| `plex.tv`, `community.plex.tv` | Plex friends' watchlists, read with the owner's Plex link | Only when Plex watchlists and **Include Plex friends** are both on | Turn **Include Plex friends** off |
| `api.trakt.tv` | Trakt lists, Trakt ratings and Trakt reviews; with Trakt sign-in also your private lists and your Trakt watch history | Only with a Trakt key saved in **Settings > Outside lists**: ratings for up to 50 titles every 30 minutes, each at most once a week; watch history every 30 minutes while **Read watch history** is on | Remove the Trakt key, and sign out of Trakt |
| `mdblist.com` | MDBList lists, read by their public link | Each time an MDBList list is read, with no MDBList key saved. Never while lookups are off | Remove your MDBList lists in **Settings > Outside lists** |
| `api.mdblist.com` | MDBList lists, read with your MDBList key | Each time an MDBList list is read, with an MDBList key saved in **Settings > Outside lists**. Never while lookups are off | Remove the key to use the public link instead, or remove your MDBList lists |
| `www.omdbapi.com` | IMDb, Rotten Tomatoes and Metacritic scores for Library movies and shows | Only with an OMDb key saved in **Settings > Metadata**: up to 20 titles every 30 minutes, each at most once a week. Never while lookups are off | Remove the OMDb key |

With the HolyArrs server, music lookups (MusicBrainz, Deezer, Wikipedia) and TVmaze go through the metadata server; your install does not contact them itself. TheTVDB is contacted only with your own TheTVDB key and PIN; otherwise TVDB ids come from TMDB and TVmaze.

When someone opens a show's season in a language other than English, the season lookup names that language (for example `language=es-ES`), so the metadata server, or TMDB with your own key, sees which app languages your people use. Title pages and Explore cards send no language.

## By choice

**Settings > Metadata** shows the exact list for the choice in force, under **Addresses for your firewall**.

| Where details come from | Addresses lookups reach |
|---|---|
| HolyArrs server | `api.holyarrs.com`, `image.tmdb.org`, `www.youtube.com`, plus `api.themoviedb.org` with a saved TMDB key (only while the metadata server is down), `api4.thetvdb.com` and `artworks.thetvdb.com` with a TheTVDB key, and `www.omdbapi.com` with an OMDb key |
| Your own keys | Never the metadata server, unless an extra is ticked. `api.themoviedb.org` and `image.tmdb.org` (with a TMDB token), `api.tvmaze.com`, `static.tvmaze.com`, `musicbrainz.org`, `api.deezer.com`, `cdn-images.dzcdn.net`, `coverartarchive.org`, `archive.org` and its numbered cover hosts (`ia<digits>.us.archive.org` and `dn<digits>.ca.archive.org`), `en.wikipedia.org`, `www.youtube.com`; `api.mdblist.com` and `webservice.fanart.tv`/`assets.fanart.tv` with those keys; TheTVDB and OMDb with their keys |
| Off | None. Pictures and details already saved keep showing |

With your own keys, artist photos come from Deezer when MusicBrainz links the artist, and album covers come from the Cover Art Archive by MusicBrainz release group.

Music charts, new music rows, streaming Top 10s, Wikipedia facts and anime maps come only from the metadata server, so they are off with your own keys. Under **Get these from the HolyArrs server** each one has its own tick box, all off by default: **Top 10 on streaming services**, **Music charts and new music rows**, **Wikipedia facts and awards** and **Anime names and episode numbers**. `api.holyarrs.com` is then asked for the ones you tick and for nothing else. In Docker, `HOLYARRS_METADATA_MODE=own+extras` ticks all four and `own+streaming+wiki` (any of `streaming`, `charts`, `wiki`, `anime` joined by `+`) ticks just those.

## Your own TMDB key and the metadata server

Set `HOLYARRS_TMDB_KEY` to your own TMDB read access token. The log then says `metadata: TMDB directly with the key from the environment`.

| Goes straight to TMDB | Still goes through the metadata server |
|---|---|
| Movie and show details, search, people and Explore lists | TVmaze show details and air times |
| TMDB lists you follow | All music lookups, charts and artist pictures |
| | Trailer lists, ratings, Wikipedia details, anime maps and extra artwork |
| | TMDB pictures when `image.tmdb.org` cannot be reached |

So with a TMDB key set, the install still registers with the metadata server and still needs it. With `HOLYARRS_TMDB_KEY` set, TMDB lookups never go to the server.

A TMDB key saved in **Settings > Metadata** works differently while you use the HolyArrs server: TMDB lookups go through the server, and only while it is not answering (an error, a timeout or no connection) do they go straight to TMDB with your key. The log says `metadata: the metadata server is not answering (...); TMDB lookups use your own TMDB key until it is back`, then `metadata: the metadata server answers again; TMDB lookups go through it again`. HolyArrs tries the server again about once a minute. Without a saved key nothing changes: lookups wait for the server.

`HOLYARRS_METADATA_URL` moves everything in the right-hand column to another server. The other server must answer the same way as `api.holyarrs.com`. A server on your local network also needs `HOLYARRS_METADATA_SERVICE_ALLOW_LOCAL=true`.

`HOLYARRS_METADATA_SERVICE_TOKEN_FILE` reads the install token from a file instead of the vault.

## Pictures in your browser

Your browser, not the HolyArrs server, may load pictures and video from `image.tmdb.org`, `i.ytimg.com`, `upload.wikimedia.org` and `static.tvmaze.com`, play trailers from `*.googlevideo.com`, and show the privacy-enhanced player from `www.youtube-nocookie.com`. A firewall in front of the server does not affect these.

## Related

- [Metadata](../library/metadata.md)
- [Environment variables](../reference/env-vars.md)
- [Updates](updates.md)
- [Trailers](../library/trailers.md)
