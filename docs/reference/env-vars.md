---
title: Environment variables
description: Every environment variable HolyArrs reads for a normal install, with its default and an example.
level: Expert
sidebar: { order: 0 }
---

Every variable the HolyArrs container reads. Most installs set only `PUID`, `PGID` and `TZ`.

## Common

| Variable | What it does | Default | Example |
| --- | --- | --- | --- |
| `PUID`, `PGID` | User and group HolyArrs runs as. Must own `/config` and your media folders. | `1000`, `1000` | `PUID=1000` |
| `TZ` | Time zone for schedules and logs. | `Etc/UTC` | `TZ=Europe/Amsterdam` |
| `UMASK` | Permission bits new files leave out. Affects new files only. | `022` | `UMASK=002` |
| `HOLYARRS_SAVE_PATH` | The downloader's save folder, as the downloader sees it. Sent with every download. | none | `/data/downloads` |
| `HOLYARRS_PORT` | Port HolyArrs listens on, 1 to 65535. Change the container side of your port mapping to match. | `6262` | `8080` |
| `HOLYARRS_ADDR` | Full listen address. Wins over `HOLYARRS_PORT`; the `-addr` start option wins over both. A bad value stops the start. | `:6262` | `0.0.0.0:8080` |
| `HOLYARRS_URL_BASE` | Serve HolyArrs under a path behind a reverse proxy. `/` ignores a path saved in Settings; left blank, it counts as not set. | none | `/holyarrs` |
| `HOLYARRS_ALLOWED_HOSTS` | Extra host names people use to reach HolyArrs, comma separated. | IPs and `localhost` | `holyarrs.example.com` |
| `HOLYARRS_TRUSTED_PROXIES` | Your reverse proxy's address or network, comma separated. Needed for real client addresses. | none | `172.18.0.0/16` |
| `HOLYARRS_IP_CHECK` | `off` starts with the **Public address** check on the **Status** page off. Changing it there later wins. | on | `off` |
| `HOLYARRS_UPDATE_CHECK` | `off` starts with **Tell me about new versions** off: no update request at all. For installs updated by Watchtower or similar. Changing the switch later wins. | on | `off` |
| `HOLYARRS_MASTER_KEY_FILE` | Read the vault's master key from its own file. The `PUID` user must be able to read it. | `/config/holyarrs.key` | `/keys/holyarrs.key` |

### Names in the Sonarr and Radarr shape

HolyArrs also reads the names Sonarr, Radarr, Lidarr and Prowlarr use, with `HOLYARRS` in front, in any case. Copy a setup from those apps and swap the app name. If both shapes are set to different values, HolyArrs stops and names both.

| Variable | Same as | Example |
| --- | --- | --- |
| `HOLYARRS__SERVER__PORT` | `HOLYARRS_PORT` | `8080` |
| `HOLYARRS__SERVER__BINDADDRESS` | The host part of `HOLYARRS_ADDR`. `*` means every address. | `0.0.0.0` |
| `HOLYARRS__SERVER__URLBASE` | `HOLYARRS_URL_BASE` | `/holyarrs` |
| `HOLYARRS__AUTH__INITIALUSERNAME` | `HOLYARRS_OWNER_NAME`. `admin` when only the password is set. | `admin` |
| `HOLYARRS__AUTH__INITIALPASSWORD` | `HOLYARRS_OWNER_PASSWORD_FILE`, with the password itself as the value. | none |
| `HOLYARRS__AUTH__APIKEY` | `HOLYARRS_API_KEY_FILE`, with the key itself as the value. It must be a HolyArrs key (`hak_` and 43 characters), not one copied from Sonarr. | none |

A value in a variable shows in `docker inspect`. For the password and the key, prefer a file: `FILE__HOLYARRS__AUTH__APIKEY=/run/secrets/holyarrs_api_key` reads the value from that file. Other names in this shape are ignored with a line in the log.

## Tracker checks

| Variable | What it does | Default | Example |
| --- | --- | --- | --- |
| `HOLYARRS_TRACKER_CHECK` | `off` stops the seeder check: HolyArrs asks no tracker, and every Release keeps the seeder count its site lists. The check asks the public trackers named in each torrent (its `udp://` announce addresses) and sends them only the torrent's info hash. | on | `off` |
| `HOLYARRS_SCRAPE_RELAY` | Base address of a relay that asks the trackers for the real seeder counts, so the checks leave from the relay's network (a VPN, for instance) and not from yours. HolyArrs sends it `POST /scrape` with JSON `{"trackers": ["udp://host:port/announce"], "hashes": ["40 hex"]}` and expects `{"answers": [{"tracker": "...", "counts": {"hash": {"seeders": 0, "leechers": 0, "completed": 0}}}]}`. If the relay fails, the Releases keep the site's numbers; HolyArrs never falls back to asking the trackers itself. Unset, HolyArrs asks the trackers directly over UDP. | none | `http://gluetun:8899` |

## Values from files

Put `FILE__` in front of any variable to read its value from a file, such as a Docker secret.

```yaml
environment:
  - FILE__HOLYARRS_ALLOWED_HOSTS=/run/secrets/holyarrs_hosts
```

HolyArrs drops one newline at the end of the file. If the file is missing, HolyArrs stops and the log names the variable and file, never the value.

## Owner and API key at start

For installs made by a tool, with nobody to open the wizard. HolyArrs reads these before it answers any request. A bad value stops the start: the page says why, and the log names the variable and file, never the value. The `PUID` user must be able to read the files. Steps are in [First run](../start/first-run.md#start-without-the-wizard).

| Variable | What it does | Default | Example |
| --- | --- | --- | --- |
| `HOLYARRS_OWNER_NAME` | Name of the owner to make when there is none yet. Needs `HOLYARRS_OWNER_PASSWORD_FILE`. Once an owner exists, it changes nothing. | none | `admin` |
| `HOLYARRS_OWNER_PASSWORD_FILE` | File holding that owner's password, at most 4096 bytes. One newline at the end is dropped. Read only while there is no owner. | none | `/run/secrets/holyarrs_owner` |
| `HOLYARRS_API_KEY_FILE` | File holding an API key for the owner, made like HolyArrs makes one: `hak_` and 43 random characters. HolyArrs keeps one key from it and replaces that key when the file changes. A key that was deleted, or removed by a password change, stops the start until the file holds a new one. Needs an owner. | none | `/run/secrets/holyarrs_api_key` |
| `HOLYARRS_API_KEY_SCOPES` | Scopes of that key, comma separated, as for a key made in **Settings > API > API keys**. | `all` | `read,write` |

## Recovery and troubleshooting

| Variable | What it does | Default | Example |
| --- | --- | --- | --- |
| `HOLYARRS_SAFE_MODE` | Start only the core: sign-in, Library, settings, backups and health. Remove it after the fix. | off | `1` |
| `HOLYARRS_METRICS` | `1` switches on `/metrics` for Prometheus ([how](../run/probes.md#prometheus)). | off | `1` |
| `HOLYARRS_LOW_MEMORY` | `1` forces low-memory mode on, `0` forces it off. Unset, it turns on at about 2.5 GiB of RAM or less. | by machine size | `1` |
| `HOLYARRS_WRITE_CAP` | Advanced. How long one database write may run before HolyArrs stops it and rolls it back. Set it only if you keep seeing "a write took too long" in the log on a very large Library or a slow disk. While one write runs, the rest of HolyArrs waits for it, so a higher cap can make the app pause instead of showing the error. Takes `90s`, `5m` or plain seconds, from `20s` to `1h`. A lower or unreadable value keeps `20s`, a higher one is cut to `1h`, and the log says so at start. Big imports keep their own longer cap. | `20s` | `5m` |
| `HOLYARRS_FOLLOW_LINKS` | `1` lets the Library scan, imports and subtitles (built-in tracks) use video and music files that are symlinks (libraries built from links into a mounted drive). A linked download is placed in the Library as a link. | off | `1` |
| `HOLYARRS_LINK_TARGETS` | Folders a followed link may point into even when its target's name has another extension than the link, or none (streaming mounts such as infinidysk name their files by id). Separate several with `:` (`;` on Windows). Needs `HOLYARRS_FOLLOW_LINKS` or a link path pair. A filesystem root or the data folder is never trusted. | none | `/mnt/infinidysk` |
| `GOMEMLIMIT` | Override the memory target HolyArrs sets for itself. | set by HolyArrs | `1GiB` |
| `HOLYARRS_SKIP_SPACE_CHECK` | Skip the free-space check before a database update. | off | `yes` |
| `HOLYARRS_CONFIG_IN_MEMORY` | Allow `/config` on a memory-backed folder. For test boxes; data is lost on restart. | off | `yes` |
| `HOLYARRS_ALLOW_DESKTOP_FOLDER` | Start with `/config` in a Docker Desktop shared folder on a Mac, after you check file locks work there. HolyArrs warns on every start. | off | `1` |
| `HOLYARRS_ALLOW_FUSE_FOLDER` | Start with `/config` on a FUSE folder that is refused, such as mergerfs. The database can be damaged there, so HolyArrs warns on every start. An Unraid user share under `/mnt/user` needs no setting: HolyArrs starts there in a slower, safer database mode with a warning. NFS and SMB stay refused. Status shows a warning while it is set. | off | `1` |
| `HOLYARRS_ALLOW_FAKEIP` | For a router or VPN in fake-IP mode (Clash, Surge) when you cannot put the addresses on its direct list. Lets HolyArrs use 198.18.x.x for its built-in detail, picture and update addresses over HTTPS only. See [Fake-IP proxies](../run/outside-hosts.md#fake-ip-proxies). | off | `1` |
| `HOLYARRS_FAKEIP_RANGES` | Your proxy's own fake-IP ranges, comma separated, on top of 198.18.0.0/15. Turns on the same exception as `HOLYARRS_ALLOW_FAKEIP`, for the same addresses. Each range must be a network address inside 100.64.0.0/10, 198.18.0.0/15, 240.0.0.0/4 or fc00::/7. | none | `100.64.0.0/10` |
| `HOLYARRS_READONLY_DOWNLOADERS` | Downloaders HolyArrs must never change, by id or address, comma separated. | none | `3,http://qbit:8080` |
| `HOLYARRS_HEALTH_URL` | Address the container health check calls. | `http://127.0.0.1:` and the port from `HOLYARRS_ADDR` or `HOLYARRS_PORT`, else `6262` | `http://127.0.0.1:6262/holyarrs` |

On/off variables accept `1`, `true`, `yes` or `on`.

## Single sign-on

Set these before start. If `HOLYARRS_OIDC_ENABLED` is present at all, even as `false`, the environment owns single sign-on and Settings only shows it. The on/off ones here take only `true` or `false`; anything else stops the start.

| Variable | What it does | Default |
| --- | --- | --- |
| `HOLYARRS_OIDC_ENABLED` | Turn on single sign-on. | `false` |
| `HOLYARRS_OIDC_ISSUER` | The provider's exact HTTPS issuer. | none |
| `HOLYARRS_OIDC_CLIENT_ID` | Registered client id. | none |
| `HOLYARRS_OIDC_CLIENT_SECRET_FILE` | File holding the client secret, at most 4096 bytes. Leave out for a public client. | none |
| `HOLYARRS_OIDC_REDIRECT_URL` | Exact callback: your address, URL base if any, then `/api/v1/auth/oidc/callback`. Also the callback for single sign-on set up in Settings: it wins over the saved one, so a domain change needs only this and a restart. There, a value that does not fit is logged and ignored. | none |
| `HOLYARRS_OIDC_ALLOW_JOIN` | New people join as members with what [new people start with](../users/roles.md#choose-what-new-people-start-with), only asking unless changed. | `false` |
| `HOLYARRS_OIDC_GROUPS_CLAIM` | Claim that carries the groups, often `groups`. Empty sets roles only in HolyArrs. | none |
| `HOLYARRS_OIDC_GROUP_ROLES` | Group to role, like `admins=admin,family=member`. Each sign-in gives the highest role; people in none are members. Never makes or changes the owner; a missing claim leaves the role alone. | none |
| `HOLYARRS_OIDC_ALLOW_LOCAL_NETWORK` | Allow a provider on your private network. | `false` |
| `HOLYARRS_OIDC_ALLOW_LOOPBACK_HTTP` | Allow plain HTTP on this machine, for testing. | `false` |
| `HOLYARRS_FORWARD_AUTH_ENABLED` | Turn on trusted proxy sign-in. | `false` |
| `HOLYARRS_FORWARD_AUTH_ISSUER` | Stable HTTPS name for the proxy. | none |
| `HOLYARRS_FORWARD_AUTH_TRUSTED_PEERS` | Proxy addresses or ranges allowed to send identity headers, comma separated. | none |
| `HOLYARRS_FORWARD_AUTH_MEDIA_ID_HEADER` | Name of a proxy header carrying the person's Jellyfin user id, so one person stays one account. The proxy must fill it only from the person's own signed-in session and strip it from incoming requests. It must be a Jellyfin user id (32 hex characters); a repeated or malformed value refuses the sign-in. Joining must be on to attach a new proxy name to an existing person. Empty ignores it. | none |
| `HOLYARRS_FORWARD_AUTH_ALLOW_JOIN` | New proxy names join as members with what [new people start with](../users/roles.md#choose-what-new-people-start-with), only asking unless changed. | `false` |

A bad setup stops HolyArrs from starting. Steps are in [Sign-in and passwords](../users/sign-in.md).

## Proxy variables

HolyArrs ignores `HTTP_PROXY`, `HTTPS_PROXY` and `ALL_PROXY`, in capitals or lowercase, on purpose. Before every outside connection, HolyArrs checks the real address it is about to reach, so that a lookup can never be steered to your local network. A proxy from the environment would connect for HolyArrs, to an address HolyArrs never sees, and that check would mean nothing.

When one of them is set, the log says so at start and the doctor shows a warning under **Network**. Posters, metadata and update checks still connect directly, and fail where your network blocks them. There is no app-wide proxy setting.

What to do instead:

- Let HolyArrs reach the addresses in [Outside addresses](../run/outside-hosts.md) through your firewall.
- For a Source that needs another route, set **Proxy** on that Source. It takes an HTTP or SOCKS5 proxy. See [Sources](../downloads/sources.md#for-experts).

## For experts

<details class="ha-more"><summary>Metadata</summary>

| Variable | What it does | Default |
| --- | --- | --- |
| `HOLYARRS_METADATA_MODE` | Where details come from: `full` (the HolyArrs server), `own` (your own keys), `own+extras` (your own keys, and the HolyArrs server for all four extras), `own+` followed by some of `streaming`, `charts`, `wiki` and `anime` joined by `+` (for example `own+streaming+wiki`: just those extras) or `off`. Set, it locks the choice in **Settings > Metadata**. A value HolyArrs does not understand turns lookups off and shows a red line in Health. | the choice in Settings, else `full` |
| `HOLYARRS_METADATA_URL` | The metadata server address. `off` means your own keys (before 1.1.0 it stopped HolyArrs at start). | `https://api.holyarrs.com` |
| `HOLYARRS_TMDB_KEY` | Your own TMDB read access token. Set, TMDB reads go straight to TMDB instead of the metadata server. | none |
| `HOLYARRS_TVDB_URL`, `HOLYARRS_FANART_URL`, `HOLYARRS_OMDB_URL` | Stand-in addresses for TheTVDB, fanart.tv and OMDb. For tests only. | none |
| `HOLYARRS_METADATA_SERVICE_TOKEN_FILE` | File holding this install's metadata server credential, read on each call. Unset, the credential lives in the vault. | none |

What still goes through the metadata server with your own TMDB key, and every other outside address, is in [Outside addresses](../run/outside-hosts.md).

</details>

<details class="ha-more"><summary>First-start shortcuts</summary>

Each adds one item at start. Used for demos and tests; the first-run wizard does the same.

| Variable | Adds |
| --- | --- |
| `HOLYARRS_MOVIES` | A movie Library folder. |
| `HOLYARRS_QBITTORRENT_URL` | A qBittorrent downloader. |
| `HOLYARRS_SOURCE_URL` | A Torznab source with no key. |

</details>

<details class="ha-more"><summary>Developer and test variables</summary>

These point HolyArrs at stand-ins for tests. Leave them unset on a real install.

| Variable | What it does |
| --- | --- |
| `HOLYARRS_FLAGS` | Comma-separated switches for features that are off by default in this release. See [Updates](../run/updates.md). |
| `HOLYARRS_DIRECT_SOURCES` | `1` lets this install ask music and TV sources itself instead of the metadata server. |
| `HOLYARRS_METADATA_SERVICE_ALLOW_LOCAL` | Allow a metadata server on the local network. |
| `HOLYARRS_METADATA_COUNT` | Count and log metadata requests. |
| `HOLYARRS_TMDB_TOKEN_FILE`, `HOLYARRS_TMDB_URL` | Test TMDB token file and stand-in address. |
| `HOLYARRS_TVMAZE_URL`, `HOLYARRS_MUSICBRAINZ_URL`, `HOLYARRS_DEEZER_URL`, `HOLYARRS_TRAKT_URL`, `HOLYARRS_PLEX_URL`, `HOLYARRS_PLEX_APP_URL`, `HOLYARRS_PLEX_DISCOVER_URL`, `HOLYARRS_PLEX_COMMUNITY_URL`, `HOLYARRS_PUSHOVER_URL`, `HOLYARRS_TELEGRAM_URL`, `HOLYARRS_YOUTUBE_URL`, `HOLYARRS_RELEASE_FEED` | Stand-in addresses for outside services. |
| `HOLYARRS_TRAILER_PASS_FIRST`, `HOLYARRS_TRAILER_PASS_EVERY` | Trailer pass timing as durations, such as `2s`. |

</details>

## Related

- [Install](../start/install.mdx)
- [Run under a path](../run/url-base.md)
- [Sign-in and passwords](../users/sign-in.md)
