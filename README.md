# Graem

**Græm** is a Telegram desktop client written in Go, with a native UI drawn by
[MyGo](https://github.com/egoist/mygo) and the Telegram API implemented by
[gotd/td](https://github.com/gotd/td). Its layout, palette and interaction
follow Telegram Desktop (`tdesktop`) as a reference; no tdesktop source or assets
are copied.

This is milestone **M1**: a usable core client, not a full tdesktop replacement.

## What works in M1

- QR login (scan with a phone, expiry countdown and refresh) and phone login
  with an SMS, app or email code, a resend timer, two-step password and sign-up;
  the session is reused on the next launch. Saved accounts can be switched from the menu, and a new account
  can be added without losing the others.
- Chat list with avatars, unread counters, pinning, mute, online dots, local
  search, Chats/Archive and custom-folder tabs with archive/unarchive,
  folder-create/rename/delete, color tags, drag-to-reorder and move-left/right
  actions, mark as read/unread, an unread-reaction heart badge, context menus
  and selection.
- Chat view with date separators and a sticky date pill, unread divider, message
  grouping, incoming and outgoing bubbles with tdesktop-style tails, sender
  names in groups, a pinned current-sender avatar above the composer in group
  chats, reply headers, clickable service messages with public/invite chat
  previews, inline
  custom emoji, emoji reaction
  chips with toggling, custom emoji reactions, a reaction-details
  dialog, inline message translation with a configurable target language, and
  “Save to Saved Messages” in message and album menus,
  polls with voting and results, location/venue/contact cards, timestamps and
  read ticks. Forum supergroups show topic tabs with unread
  counters, General, topic creation and topic-scoped history and sending.
- Sending text (Enter sends, Shift+Enter adds a line), optimistic pending
  messages, replies, forwarding, scheduled messages with date/caption editing,
  media replacement and repeat periods, editing, deleting, copying and pinning messages, and an
  emoji/sticker/GIF panel with categories, installed sticker sets, keyword/emoji
  sticker search, sticker-set removal and saved GIFs with right-click send/remove, opened by hover or click and closed when the pointer
  leaves or the window loses
  focus; the attach menu sends files, locations/venues
  with a manual coordinate picker and OpenStreetMap previews, contacts from
  the address book, polls
  (anonymous, multiple-choice or quiz with explanation) and to-do lists with
  completion toggles; multi-select supports batch forwarding, copying and
  deleting, message links can be copied from the context menu, which also plays
  videos, saves attachments and jumps to replies; Up in the empty composer
  edits the last message, and chats export to an HTML/JSON ZIP with contacts
  and optional media; typing `@bot query` shows inline bot results and sends
  the selected one; t.me links in messages
  open the target chat at the linked message.
- Real-time updates: new/edit/delete, read receipts, typing and online status,
  dialog pinning. Message rows and icon buttons expose accessibility labels,
  and icon-only controls are focusable buttons with roles and tooltips.
- Global and in-chat message search through `messages.searchGlobal` and
  `messages.search`, with a scope switch, All/Photos/Videos/Files/Links filters,
  date presets in both scopes, a sender picker in chat search and a folder
  filter in global search, debounced input, paged results, chat/sender/date
  previews, jump-to-message context loading with highlighted matches and a
  “back to latest” bar, cached recent searches and local chat/contact
  suggestions while typing.
- Encrypted SQLite cache for peers, contacts, contact notes, dialogs, folders,
  forum topics, messages, entities, media, drafts, sticker sets/documents,
  message reactions, translations and custom-emoji documents, so the chat
  list, opened chats, reactions, translations and sticker panel survive a
  restart. With a stored
  session it also starts straight from the cache while the network reconnects.
  The schema mirrors tdesktop's data model (see
  [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)).
- Contacts from `contacts.getContacts`, merged into peers and cached; users can
  be added by phone, renamed, given a private note, removed from the info panel,
  or imported/exported as CSV.
- Media: profile photos, mixed photo and video album grids with a play overlay,
  inline animated GIF/APNG messages, animated TGS stickers rendered by the
  tlottie native library through MyGo's ffi/purego layer (RGBA frames, no cgo),
  file cards, static sticker thumbnails, file
  downloads and attachment uploads, with automatic download rules per chat
  type, media type and size limit, including metered connections, and a
  downloads window with progress, cancel, retry, open and reveal actions, and
  a persistent file archive grouped by chat; a photo viewer
  with zoom, scrolling, previous/next navigation, album-aware swiping and
  saving, a video viewer with streamed playback, play/pause, seeking and
  timestamps, and inline
  tdesktop-style photo sizing and grouped albums, web page/link preview cards,
  dice, bot-game, invoice, giveaway, story-mention and paid-media cards,
  call service details and Premium/Stars/TON gift service text,
  voice/audio playback with
  play/pause, 0.5–2× speed, volume control and queue navigation, Telegram
  voice waveforms or progress seeking, timestamps
  and an optional larger player dialog; the photo and video viewers open
  in their own native dialog windows over the chat, with a transparent title
  area that doubles as the window drag handle. Ogg Opus is transcoded
  through `ffmpeg` when the built-in decoders cannot play it.
- Proxy support: automatic system detection (environment, GNOME, macOS and
  Windows settings, including platform PAC auto-config), explicit PAC scripts
  over HTTP(S) or local files, a manual SOCKS5/HTTP proxy with optional
  authentication, and Telegram MTProto proxies, with t.me/tg:// link and QR
  import, in a tdesktop-style connection dialog in Settings > Advanced.
- Light, dark and system themes using the classic tdesktop palette, plus four
  local chat-background palettes and cloud themes from `account.getThemes` with
  their base theme, accent color, outgoing message gradient and wallpaper.
- Info panel with group/channel name, description/photo editing, linked
  discussion chats, a searchable member list, join requests, member removal
  and admin promotion/demotion with rank and common rights (where the account
  is an admin), contact notes,
  user block/unblock with blocked-list sync,
  group/channel invite-link management, settings in its own window
  (account with name/username/bio/photo editing, username availability
  checks, plus a drag/zoom square crop
  editor, notifications and sound,
  privacy and security with last-seen/photo/call/phone/group/voice/forward
  visibility, always/never exceptions, two-step verification, active session/device management, theme,
  interface scale,
  language, message text size/density, session passcode, data paths, data and
  storage cache stats with media-cache clearing and database compaction,
  about, logout), desktop notifications and unread badge, and per-chat notification
  rules (mute durations, message previews and per-chat sound) from the chat
  menus and the info panel.
- Custom transparent title bar with a compact app menu on the left, keyboard
  shortcuts, a Show/Quit tray icon and remembered window geometry.
- zap logging to a rotating file and the console.

Everything else is deliberately left for later milestones; see
[docs/ROADMAP.md](docs/ROADMAP.md).

## Requirements

- Go **1.27.3** or newer (MyGo 1.0.0-beta.13 requires it).
- [just](https://github.com/casey/just) and the MyGo CLI (`mygo`), which builds
  the bundled tlottie Rust library for the host.
- Rust with cargo for the tlottie native library; it is loaded at runtime
  through MyGo's ffi/purego layer, so the Go build itself still uses
  `CGO_ENABLED=0`.
- A display with GPU support for the native UI (Linux, macOS or Windows).
- Your own Telegram `api_id` and `api_hash` from
  [my.telegram.org/apps](https://my.telegram.org/apps). Graem never embeds
  official client credentials.

## Configure

Credentials are read from the environment or from
`$XDG_CONFIG_HOME/graem/config.json` (default `~/.config/graem/config.json`):

```json
{
  "api_id": 123456,
  "api_hash": "0123456789abcdef0123456789abcdef",
  "theme": "system",
  "chat_background": "default",
  "ui_scale": 1,
  "message_font_scale": 1,
  "message_density": "normal",
  "cloud_theme_id": 0,
  "cloud_theme_title": "",
  "cloud_theme_mode": "",
  "cloud_accent": 0,
  "cloud_message_colors": [],
  "cloud_wallpaper_file": "",
  "language": "",
  "notifications": true,
  "notification_sound": true,
  "send_on_enter": true,
  "auto_download_private": true,
  "auto_download_groups": true,
  "auto_download_channels": true,
  "auto_download_photos": true,
  "auto_download_videos": false,
  "auto_download_files": false,
  "auto_download_audio": false,
  "auto_download_max_mb": 10,
  "auto_download_metered": false,
  "proxy_mode": "system",
  "proxy_pac_url": "",
  "proxy_mtproto_host": "",
  "proxy_mtproto_port": 0,
  "proxy_mtproto_secret": "",
  "proxy_scheme": "socks5",
  "proxy_host": "",
  "proxy_port": 0,
  "proxy_username": "",
  "proxy_password": "",
  "log_level": "info"
}
```

Environment variables override the file:

```sh
export GRAEM_API_ID=123456
export GRAEM_API_HASH=0123456789abcdef0123456789abcdef
```

Other variables: `GRAEM_DATA_DIR`, `GRAEM_CACHE_DIR`, `GRAEM_SESSION`
(session file path), `GRAEM_PROXY_MODE` (`system`, `disabled`, `manual` or
`pac`, `mtproxy`), `GRAEM_PROXY_PAC_URL` and `GRAEM_LOG_LEVEL`.

The API values supplied through the environment are not written back when
settings are saved.

## Build and run

```sh
just build            # bin/graem
just run              # go run .
just check            # gofumpt check + vet + tests + build
just package          # native package for this platform, in dist/
just package-all      # linux/amd64, linux/arm64, windows/amd64, darwin/universal
just logs             # tail the log file
```

Packaging uses `mygo build`, which builds the tlottie library for each target.
Cross-target Rust builds need the matching `rustup target`, and Linux-to-Windows
or non-host Linux builds need `cargo-zigbuild` and Zig; macOS bundles build on
macOS. Outputs, installers and update archives go to `dist/`.

App icons live in `assets/icons`, copied from tdesktop's
`Telegram/Resources/art`. `mygo.json` points packaging at the 1024 px PNG, and
the native window uses the embedded 512 px PNG at run time.

If no credentials are configured, Graem opens a page explaining where to put
them; fix the environment or the config file and press **Retry**.

## Files

- Session: `~/.config/graem/session.json` (mode `0600`; contains the Telegram
  auth key; AES-GCM encrypted when a session passcode is set).
- Per-account cache: `~/.config/graem/accounts/<user_id>/cache.db` (SQLite,
  mode `0600`, encrypted through an XTS VFS) and `cache.key` (mode `0600`; its
  32-byte key is encrypted with the session passcode when one is set).
- Account index: `~/.config/graem/accounts.json` and
  `~/.config/graem/account.json` (mode `0600`; user ids and names only).
- Saved sessions: `~/.config/graem/accounts/<user_id>/session.json` (mode
  `0600`), copied from the active `session.json` on login, switch and quit.
- Updates state: `~/.config/graem/updates.json`.
- Logs: `~/.config/graem/logs/graem.log` (rotated, 10 MB × 5, 14 days).
- Media cache: `~/.cache/graem/media`.
- Downloads: `~/.config/graem/downloads`.

`GRAEM_DATA_DIR` and `GRAEM_CACHE_DIR` move the data files, cache database
and media cache respectively.

## Shortcuts

| Shortcut | Action |
|---|---|
| Enter / Shift+Enter | Send / new line |
| Ctrl+F | Search the current chat; with no chat, focus chat-list search |
| Ctrl+Shift+F | Global message search |
| Ctrl+O | Attach a file |
| Ctrl+E | Edit the last outgoing message |
| Ctrl+Shift+U | Mark the current chat as unread |
| Ctrl+, | Settings |
| Ctrl+Tab / Ctrl+Shift+Tab | Next / previous chat |
| Ctrl+Q | Quit |
| Esc | Clear selection/popovers, close info/settings/viewer or leave a narrow chat |
| ← / → | Previous / next photo in the viewer |
| + / − / 0 | Zoom in / out / reset in the viewer |
| Ctrl+S | Save the open photo |

## Architecture

- `internal/tg` — gotd client, QR and phone authentication state machine,
  updates manager, dialogs/history/search/send/media RPCs.
- `internal/model` — the main-thread session registry: peers, dialogs,
  histories, messages, message grouping and date/unread rows.
- `internal/store` — SQLite cache (pure-Go `modernc.org/sqlite`): schema,
  asynchronous single-writer queue, save/load of peers, contacts, dialogs,
  drafts and messages.
- `internal/ui` — the MyGo native views: root, auth, chat list, chat, message
  bubbles, composer, info panel and settings.
- `internal/media` — disk cache and bitmap loading for avatars, photos and file
  thumbnails.
- `internal/app` — window, menu, notifications, badge and wiring of the UI to
  the Telegram client.
- `internal/theme`, `internal/i18n`, `internal/config`, `internal/logging` —
  tdesktop palette/metrics, English/Chinese strings with localized dates and
  times, settings and zap.

All UI and model mutation runs on the main thread; network work, SQLite
cache reads, media decoding and GIF/sticker player construction run in
background goroutines and post results back with `Window.Update`, so opening
a chat never waits on a busy cache. See
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the details.

## Known limitations

- M1 targets a core chat experience with a basic account switcher. Switching and
  adding accounts is disabled while a session passcode is set. Custom folders are created,
  renamed, colored and reordered through `messages.updateDialogFilter`; their
  peer filters are built from selected chats. Each chat exposes shared media
  tabs for photos/videos, files, links, voice and audio with paging and
  download/play/open actions. Groups and channels expose
  invite-link management with names, usage limits, expiry, approval-required
  links, all-admin filtering, copy, edit, revoke and delete actions.
  Voice/video calls, stories, bots, mini apps, payments and many menus are not
  implemented yet.
- Admin promotion/demotion exposes common rights and a rank; anonymous admins,
  granular per-right editing and basic-group admin tools are simplified.
- Ogg Opus playback falls back to an installed `ffmpeg`; without it the audio
  player reports the format as unsupported.
- Cloud themes apply their base theme, accent, message gradient and wallpaper;
  animated or pattern wallpapers are shown as a still cover image.
- Polls can be viewed, voted in and created, including multiple-choice, quiz
  and explanation modes; to-do lists can be created, rendered and their items
  completed. Map previews in messages are not implemented.
- Animated stickers use tlottie exclusively. The Rust source is vendored in
  `third_party/tlottie` (this repository uses SHA-256 Git object IDs, which
  cannot reference a SHA-1 submodule commit) and `just native` builds its
  dynamic library with `mygo native build`; downloaded stickers, GIFs, voice,
  audio, video and saved media files are kept in the media cache and survive
  restarts.
- Forum topics have tabs, creation and topic-scoped history and sending, but the
  topic bar loads the first 100 topics, topic history is not cached offline, read
  receipts are per chat rather than per topic, and topic creation sets a title
  only.
- Search filters cover media type, sender (in-chat), date presets and folders
  (global). Custom date ranges and sender filters in global search are not
  implemented; the sender picker lists the two sides of a private chat or recent
  channel members, not basic-group members.
- Multi-select covers batch forwarding, copying and deleting; Saved Messages is
  available from the forward picker. Scheduled text and media messages can be
  listed, sent now, cancelled, given a new date or caption and repeated, and
  their media file can be replaced or added.
- The SQLite cache stores the subset of tdesktop's cache needed by M1 (no
  stickers, trusted peers, search suggestions or file locations). Its key file
  is 0600; without a session passcode that key is stored next to the database,
  so it protects copied database files but not a compromised account directory.
- Offline start needs one successful online launch first, which writes
  `account.json` and the cache. Without network the app reconnects in the
  background; sending is disabled until the session is ready again.
- The session is encrypted with a local passcode and the cache key file is
  protected by it, but the cache key is stored in the account directory when no
  passcode is set; protect that directory. Account switching is unavailable
  while a passcode is set. A manual proxy password, if set, is stored in the
  0600 config file.
- System proxy detection covers environment variables and the GNOME, macOS and
  Windows settings. Manual SOCKS5/HTTP proxies are configured in Settings >
  Advanced, with a connection test that reports latency or failure. PAC
  scripts are supported through an explicit URL or local file, system
  auto-config URLs are detected, and MTProto proxies accept hex or base64
  secrets. A network that cannot reach Telegram
  keeps Graem on the connecting screen or on the cached account.
- Message tails and some fine tdesktop layout details are simplified in M1.
- Attachments are uploaded as photos or plain documents; captions are supported.
  The photo viewer stays within the photos of an album, while video cells open in
  the video viewer; media editing is not implemented.

## License

Apache License 2.0. See [LICENSE](LICENSE).

Telegram Desktop and gotd are separate projects under their own licenses. Graem
uses tdesktop only as a behavioral and visual reference.
