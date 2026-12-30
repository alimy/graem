# Graem architecture

Graem mirrors the useful boundaries of tdesktop without copying its code:

```
main.go
  internal/app       window, notifications, wiring
  internal/ui        MyGo native views (main-thread only)
  internal/model     session registry and chat-row model (main-thread only)
  internal/media     media disk cache and bitmap signals
  internal/store     SQLite cache for peers, dialogs, messages and drafts
  internal/system    system/PAC proxy detection and SOCKS/HTTP tunnels
  internal/tg        gotd client, auth, updates and RPC
  internal/theme     tdesktop palette, metrics, colors
  internal/i18n      English / Simplified Chinese strings
  internal/config    JSON settings, XDG paths, env overrides
  internal/logging   zap + lumberjack + gotd logzap bridge
```

The dependency direction is `ui -> model`, `ui -> media`, `app -> ui/tg/store`,
`store -> model`, and `tg -> model` (it builds model data; it never imports the
UI). `model` does not know about gotd or SQLite. This keeps the network layer
replaceable and the views testable with a fake service and a fake store.

## Threading

- **Main thread**: all MyGo elements, signals and `model.Registry` mutations.
  The registry has no locks because only the main thread touches it.
- **gotd goroutine**: `telegram.Client.Run` owns the connection, the auth loop
  and the updates manager. Update handlers parse raw TL into model values and
  hand them to `app`, which posts them to the window.
- **QR goroutine**: `qrlogin.QR.Auth` is a long poll; it runs with its own
  cancelable context and reports tokens/results through a channel back to the
  auth loop.
- **Media goroutines**: download and decode off the main thread; the resulting
  `image.Image` is posted to the main thread, where `ui.NewBitmap` creates the
  GPU-backed bitmap and a signal wakes the rows that show it.
- **Store writer**: `internal/store` owns one writer goroutine. UI calls only
  enqueue values (never touch `*sql.DB`), the writer coalesces them into
  transactions. Reads for cache warm-up and `CachedMessages` use the same
  handle under WAL, so they do not block on the writer.

`App.post` is `Window.Update`, so any goroutine can safely hand work back to the
UI. `mygo.Dialog.*` is blocking and is always called from a goroutine, with the
answer posted back.

## Authentication

`internal/tg/client.go` runs this loop inside `Client.Run`:

1. `Auth().Status` decides whether the stored session is already authorized.
2. Authorized: start the session.
3. Not authorized: show the welcome screen and wait for UI commands.

The sign-in state machine supports two paths that share one client:

- **Phone**: `SendCode` → code screen → `SignIn`; then either two-step password,
  sign-up (with the terms of service), or success.
- **QR**: `qrlogin.OnLoginToken(&dispatcher)` creates a one-shot latch, then
  `Client.QR().Auth` exports tokens and waits for the phone to accept one. Each
  token is rendered to a QR image on the main thread. `SESSION_PASSWORD_NEEDED`
  falls back to the password screen, because `Client.QR()` does not install a
  password callback.

The update dispatcher must be installed before `Client.Run`, and the updates
manager is configured with `BeforeRunPass`: `updateLoginToken` has to reach the
dispatcher before the manager's `Run` starts. Using `BeforeRunBuffer` would
deadlock QR login. The token image is generated with `qr.Encode(...).PNG()`
instead of `Token.Image()`, which does not scale its pixels in rsc.io/qr.

Before the network handshake finishes, `app` can show a cached account:

1. If the session file is non-empty, `account.json` names the last user and its
   `accounts/<id>/cache.db` exists, open the store and build a minimal self peer.
2. `ui.OnCached` switches to the main screen with the cached peer list, dialogs
   and drafts; `connected` stays false, so the sidebar shows **Connecting…** and
   the composer refuses to send.
3. If the stored session turns out to be unauthorized, `OnAuth(StepWelcome)`
   drops the preview, closes the store, removes `account.json` and returns to
   the welcome screen. The database is kept for a future login.

After success:

1. `Client.Self` gives the logged-in user; `account.json` is written (id, title,
   username; no secrets) for the next offline start.
2. The UI receives `OnReady`, switches to the main screen and marks the
   connection ready.
3. `updates.Manager.Run` starts with a persistent state file.
4. `messages.getDialogs` loads the first 100 conversations for the main folder
   and for Archive (folder id 1), merges them and replaces the cached list.
5. The account cache is opened (or reused), its snapshot is posted to the UI if
   it was not already shown, then `contacts.getContacts` refreshes contact flags
   in the background.

Logout calls `telegram.Client.LogOut`, clears the update state, cancels the
session context and returns to the welcome screen; the client itself keeps
running unauthorized, ready for a new sign-in.

## Updates

`internal/tg/updates.go` registers dispatchers for new/edit/delete messages,
read inbox/outbox, typing, online status, dialog pinning and `updateMessageID`.
Each handler:

1. absorbs the `tg.Entities` into the peer cache;
2. parses messages with the senders/access hashes it now knows;
3. calls the matching `Handler` method.

`app` posts each event to the main thread, where `ui.App` applies it to
`model.Registry`, wakes fine-grained signals and enqueues the changed values
into the SQLite store.

Sending is optimistic: the UI appends a message with `StatePending` and a
negative ID, then `SendText` sends with a random ID. `updateMessageID` replaces
the pending ID with the server ID; the server message update then fills in the
real date/media. If a server message arrives before the ID mapping, the pending
message with the same text and reply is removed to avoid a duplicate.

Scheduled messages use a dialog with the app's `Calendar` and `TimeInput`,
prefilled from the draft; `SendTextScheduled` sets `messages.sendMessage`'s
`ScheduleDate` and confirms success through `OnScheduled`. The chat menu opens a
scheduled list backed by `messages.getScheduledHistory`, with send-now
(`messages.sendScheduledMessages`), cancel (`messages.deleteScheduledMessages`)
and text reschedule (delete then send with a new `ScheduleDate`) actions. The
edit dialog also offers **Replace media**/**Add media**: the chosen file is
uploaded and `messages.editMessage` receives an `InputMediaUploadedPhoto` or
`InputMediaUploadedDocument` together with the schedule date and repeat period,
so the existing scheduled message keeps its ID and schedule.

Forwarding is not optimistic: the message menu or the selection bar opens a
filtered dialog picker, then `messages.forwardMessages` runs with fresh random
IDs. `consumeUpdates` applies the returned
`updateNewMessage`/`updateNewChannelMessage`, and a success toast confirms the
forwarded message; failures go through the usual error toast.

The picker always prepends a synthetic **Saved Messages** entry for the current
self peer; forwarding to it uses `InputPeerSelf` and reloads dialogs so the saved
chat appears in the sidebar.

`model.MessageLink` builds `t.me/<username>/<id>`, `t.me/c/<id>/<id>` for
private channels or a `tg://openmessage` fallback for other peers; the context
menu copies it with the usual clipboard path. Message links are also parsed on
click: username links resolve via `contacts.resolveUsername`, known `t.me/c`
channels open directly, and the target message is loaded with the usual
history-around flow.

Selection is part of `model.History`: `Selecting` and `Selected` feed
`ChatRow.Selecting`/`Selected`, so toggling one message rebuilds the visible
rows and the flattened list. Every bubble gets a check circle and a transparent
click layer while selecting (covering photo, video and album media so clicks
select instead of opening viewers); the selection bar hides the pinned bar and
offers forward, copy and delete for the chosen IDs.

## Model and chat rows

`model.Registry` owns:

- `Peers`: users, basic groups and channels, keyed by `user:<id>`,
  `chat:<id>` or `channel:<id>`; a peer keeps its access hash and photo.
- `Dialogs`: ordered chat-list entries and their unread state.
- `Histories`: messages of each conversation, loaded newest first from the
  server and stored oldest first.
- `Message`: text, entities, media location, reply ID, state and local random ID.
- `History.RowsSig`: the flattened list the UI actually renders.

A row is a date separator, an unread divider, the top loader, or a message.
Consecutive photo messages with the same non-zero `GroupedID` become one
`ChatRow.Album`; the UI draws a 2/3-column grid, a single caption and one footer,
while selection/forward/delete address every message in the album. Other media
types stay individual for now. Message rows carry a group position
(`Single/First/Middle/Last`) computed with tdesktop's rule: same sender, same
day, no service message, and less than 15 minutes apart. Avatars appear at the
bottom of a group, sender names at the top of a group in group chats. Rows are
rebuilt on edits, deletions and day changes; a state-only change just bumps
`Message.Rev`.

## UI

Views are written once and follow signals.

- The root view switches between the config-missing page, authentication and
  the main screen. The main screen is a sidebar plus a chat area, with the info
  panel as a third column on wide windows and as a replacement on narrow ones.
- The chat list is a fixed-height `ui.List` (62 DIP rows), with the selection
  bound to `App.Selected`. A `ui.Watch` opens the selected conversation.
  **Chats/Archive** and custom folder chips filter the list in a horizontally
  scrolling strip; switching folders clears a selection that belongs to another
  list. Custom chips drag to reorder, and the context menu moves them left or
  right; both write `messages.updateDialogFiltersOrder`. The chat menu moves a
  peer with `folders.editPeerFolders` (folder 1 to archive, 0 to restore) and
  applies `OnArchived` locally. `messages.getDialogFilters` supplies custom
  folders; each folder's dialogs are fetched lazily with
  `messages.getDialogs(folder_id)` and cached in the UI.
- The message list is a variable-height `ui.List` over `History.RowsSig`, with
  `FollowEnd`. Only visible rows are built; rows read peer/message signals so
  avatars and ticks update without rebuilding the list. Each message/date/
  unread row gets an accessibility label (sender, time, preview); icon-only
  controls are focusable buttons or menu buttons with localized labels and
  tooltips, and selection checks are checkboxes. Message, album, service and
  gift bubbles are focusable groups with preview/type labels (including media
  kinds plus captions), so Shift+F10/Context Menu opens their context menus;
  album menus cover view/save/pin/reply navigation and service messages have
  copy/link/delete menus. Keyboard shortcuts add Ctrl+Shift+A select-all,
  Ctrl+Shift+C copy-selected and Alt+Up/Down chat switching alongside the
  existing Ctrl+F/E/U/Comma/O/Tab/Q and Escape handling. Service messages use
  `model.ServiceAction` plus localized templates; actor, target and community
  names become `ui.Link` runs, and peer targets route through the same chat
  opener as Telegram links. Service-action users/targets resolved from the
  client peer cache are emitted with history/search/update batches so community
  names survive offline restarts; unknown peers render localized fallbacks
  (`a user`, `a chat`, `a community`) and groups/channels open the
  unavailable-preview offline state instead of a dead toast. A not-joined group/channel link opens a chat
  preview built from `channels.getFullChannel`/`messages.getFullChat` plus the
  last five public messages; **Join** calls `channels.joinChannel`, adds the
  dialog and opens the chat. `t.me/+hash`, `t.me/joinchat/hash` and
  `tg://join?invite=` links use `messages.checkChatInvite` for a title/about/
  members/photo preview and `messages.importChatInvite` to join; request-required invites show a
**Request to join** action and confirm the pending request. Opening a chat never reads
  SQLite on the UI thread: cached messages, forum topics, sticker documents and
  custom-emoji documents load in goroutines and post back, while network
  history starts immediately. This avoids blocking for SQLite's busy timeout
  when the serialized cache writer holds the database.
- Chat selection is idempotent: the selected-peer watch skips a key that
  `openChat` already opened, so programmatic opens do not run twice. Reading a
  chat no longer sorts the whole dialog list; only the unread total is
  recounted.
- Store open/close is serialized so cached-preview startup and the network
  "ready" event cannot open the same encrypted database twice. Close drains
  the write queue for up to three seconds, then cancels the current job and
  stops the writer instead of blocking shutdown indefinitely.
- Media decoding rejects inputs over 64 MiB or 80 megapixels before decoding.
  Chat bubbles use a dimmed cover backdrop instead of a per-image Gaussian
  blur, since many blurred photo layers could stall the first frame of a
  media-heavy chat.
- A UI watchdog logs all goroutine stacks if the main-thread heartbeat stops
  for four seconds. It writes an `ui thread stalled` error to the app log,
  which tells a blocked RPC, database call or renderer apart from general
  slowness.
- Gift service messages render a centered card with a heart badge, localized
  actor text and the paid price when present (Premium days, Stars and TON).
- Call service messages include missed/busy/outgoing/incoming, video calls,
  call duration, group-call ended state and scheduled group-call dates, plus a
  **Call back** menu action for user calls.
- Active calls use `telegram/calls` for 1:1 DH signaling and WebRTC media
  transport: `StartCall` drives `phone.requestCall`/`confirmCall`, incoming
  requests surface through `OnIncomingCall`, and `AcceptCall`/`RejectCall`/
  `EndCall` map to `acceptCall`/`discardCall`. The active call window shows
  peer avatar/name, calling/connecting/connected timer, mute toggle and
  accept/decline/end controls; header/profile call buttons start calls. The
  audio/video RTP encoding pipeline is not wired yet, so media stays silent.
- Paid media shows a locked card with the Stars price, item count and an
  **Unlock** action, or the unlocked state when extended media is present.
  Unlocking calls `payments.getPaymentForm` + `payments.sendStarsForm` for
  `XTR` (Stars) invoices, then refreshes the message; `updateMessageExtendedMedia`
  is handled through `OnPaidMediaUnlocked` and fills `Media.PaidItems` and
  `PaidUnlocked` in place. Card/non-Stars payment forms report an unsupported
  error and payment verification URLs are surfaced as an error.
- Story-mention media renders an avatar/name card and opens the story viewer
  (`stories.getStoriesByID`, photo/video viewer reuse).
- Giveaway media renders quantity/months or Stars, prize description, end
  date and new-subscriber restriction; giveaway-result messages show winners,
  unclaimed prizes and refund state.
- Invoice media renders a card with title, description, localized currency
  amount, test-invoice label, receipt state and a **Pay** action; payment uses
  the same Telegram Stars flow as paid media, while non-Stars invoices remain
  unsupported in-app.
- Dice messages render the large dice emoji with the rolled value; game
  messages render a card with title, description, optional photo and bot-game
  label. Both are cached in `message_media`.
- Inline bot keyboards (`replyInlineMarkup`) are parsed into message button
  rows: URL buttons open the existing link router, WebApp buttons open an
  embedded untrusted mygo WebView window (`Hooks.OpenWebWindow`), callback
  buttons call `messages.getBotCallbackAnswer` (toast/URL answer), and copy
  buttons write to the clipboard. Full Telegram WebApp `initData` JS bridge is
  not injected yet.
- Story mention media renders a card; clicking it loads the story with
  `stories.getStoriesByID`, converts the photo/video media into a synthetic
  message, and opens the existing photo viewer or video player (with loading
  and unavailable-story toasts). Unsupported story media is rejected.
- Web page media renders a tdesktop-style card: uppercase site name, title,
  description and an optional thumbnail, with the whole card opening the URL
  through the platform shell or the Telegram link router. URL/site/type/author
  fields are cached with the message media.
- Photo messages follow tdesktop's 430 DIP bubble cap: media content is
  capped at `BubbleMaxWidth - 2*BubblePadX` (408 DIP), so the image plus the
  11 DIP side paddings never exceeds the bubble. The same 408 DIP cap drives
  caption minimum widths and album grids. Images keep aspect-preserving cell
  sizing; cells that do not match get a dimmed cover backdrop. Albums use
  tdesktop's two/three/four-cell layouts (with a grid fallback for larger
  groups) instead of a fixed two-column grid. Spoiler photos, videos and album
  cells stay blurred behind a centered label and do not auto-download the full
  media until revealed; a small `Media.Thumb` preview is decoded and blurred
  underneath, and the reveal state is runtime-only (`Message.MediaRevealed`),
  while `Media.Spoiler`, the spoiler thumbnail size and `messages.ttl_period`
  are parsed from `messageMediaPhoto`/`messageMediaDocument` and cached.
  Messages with `TTLPeriod > 0` show a timer badge with an accessible label in
  the bubble footer.
- Bubbles use the tdesktop palette (`s.LightDark` pairs), 12 DIP corners with
  6 DIP attached corners, 430 DIP maximum width and 11/8 DIP padding. The last
  message of a group gets a 0 DIP tail corner and a tdesktop-style pointed tail
  painted in the bubble's fill color (or the bottom cloud gradient color). Text entities
  become `ui.RichText` runs; links become `ui.Link`. `messageEntityCustomEmoji`
  runs become 18 DIP inline objects rendered from cached custom-emoji
  thumbnails, with the original emoji as the fallback. Custom emoji reactions
  use the same static thumbnail path rather than the animated sticker video
  runtime, so switching chats cannot churn GStreamer players on the main
  thread. GIF/APNG frames and TGS players are built off the UI thread, and
  players evicted from the caches close asynchronously. Reaction chips render
  below the bubble (outside its background), align with the message side and
  toggle through `messages.sendReaction`; `updateMessageReactions` replaces the
  chip list. Custom-emoji documents are fetched with
  `messages.getCustomEmojiDocuments` and rendered from their cached thumbnails. A reaction-details dialog calls
  `messages.getMessageReactionsList` and lists the reacting peers.
- Message and album menus offer **Translate**; it calls
  `messages.translateText` for `translate_language` (default: the app UI
  language) and shows the result in a panel under the bubble, toggleable from
  the menu or its close button. **Open translation window** keeps the larger
  dialog with the original preview and a quick target-language menu. Settings >
  Chat also exposes the target-language choice. Translations are cached with
  the message and copied from the context menu without another request.
- A sticky date pill overlays the top of the message list when a date separator
  has scrolled out of view. A 50 ms ticker reads `ui.List.Visible`, scans back
  to the nearest date row and updates `App.stickyDate`; it hides while the date
  row itself is visible. Sender avatars are not sticky: they are drawn only at
  the start of each incoming message group and scroll with their rows.
- The composer is a `ui.TextArea` (1–8 lines), Enter/Shift+Enter handling via
  `OnTextKey`, an emoji popover, a file/location/contact attachment menu and a
  circular send button. Locations and venues go through
  `messages.sendMedia` with `inputMediaGeoPoint`/`inputMediaVenue`, contacts
  through `inputMediaContact` with a generated vCard.
- Forum supergroups open a horizontally scrolling topic bar: `messages.getForumTopics`
  supplies topics, General is added when absent, and `+` creates one with
  `messages.createForumTopic`. Selecting a topic resets the peer's history and
  loads it with `messages.getReplies(top_msg_id)`, while sending sets
  `reply_to.top_msg_id` (and keeps `reply_to_msg_id` for real replies). Incoming
  messages carry `reply_to.top_msg_id` as `Message.TopicID`; updates from other
  topics update the dialog preview without entering the open topic's history.
- Channels open a join-request list through `messages.getChatInviteImporters`
  (`requested`), with accept/decline through `messages.hideChatJoinRequest`.
- Channels open a member list through `channels.getParticipants` (first 200
  recent members plus the admin list), with local name/username filtering,
  owner/admin labels and ranks, and the current account's ability to manage
  admins. Selecting a member opens their chat; the context menu removes them
  through `channels.editBanned`, promotes or edits admins through
  `channels.editAdmin` (change info, delete messages, ban/invite users, pin,
  video chats, rank) and demotes them with empty `chatAdminRights`.
- The info panel's **Shared media** entry opens a paged dialog backed by
  `messages.search` filters for photos/videos, documents, URLs, voice and
  music, with media tiles plus file/link/audio rows and load-more paging.
- Invite-link management uses `messages.getExportedChatInvites` with either
  `inputUserSelf` or `inputUserEmpty` for all admins, `messages.exportChatInvite`
  with optional title/usage/expiry/`request_needed`,
  `messages.editExportedChatInvite` for rename/limit/revoke, and
  `messages.deleteExportedChatInvite`. `channels.getFullChannel` exposes
  `linked_chat_id`; the response chats are cached so the info panel can open
  the discussion group.
- The info panel offers group/channel editing through `channels.editTitle` or
  `messages.editChatTitle`, `messages.editChatAbout` and
  `channels.editPhoto`/`messages.editChatPhoto`; `OnPeerInfo` applies the new
  name/description and a full-chat refresh updates the photo peer.
- The info panel offers **Add to contacts** (`contacts.importContacts`), and
  **Edit/Delete contact** (`contacts.addContact`/`contacts.deleteContacts`) for
  users. Editing a contact also sends the private note as a conditional
  `note` field, shown in the info panel and loaded with `users.getFullUser`.
  Contact changes come back through `OnPeers`/`OnContact`/`OnContactNote`,
  update the peer name/flags/note and persist them. Block/unblock uses
  `contacts.block`/`contacts.unblock`, refreshes the blocked list with
  `contacts.getBlocked` on ready, and stores the flag in the peers table.
- Profile and group photo changes decode the chosen image, open a square crop
  editor (cover scaling, drag bounds, 1–3× zoom), render a 512×512 JPEG with
  Catmull-Rom scaling, then upload it through `photos.uploadProfilePhoto` or
  `channels.editPhoto`/`messages.editChatPhoto`.
- Settings > Account opens a profile dialog (`account.updateProfile` for first
  name, last name and bio, `account.checkUsername` + `account.updateUsername`
  for the handle,
  `photos.uploadProfilePhoto` for the avatar); returned users and `OnUsername`
  update the sidebar, settings and cached self peer.
- Search is a `ui.Dialog` with a debounced `TextInput`; results bind to a
  signal list and show the peer/sender, time and one-line preview. A scope
  switch selects global (`messages.searchGlobal`) or the current chat
  (`messages.search`). Both scopes share a media-type filter and date presets
  (`min_date`); the current chat adds a sender picker (`from_id`, members from
  `channels.getParticipants` or the two sides of a private chat), and global
  search adds a folder filter (`folder_id`). The options travel with the paging
  state, so a changed filter drops stale pages. Selecting a result closes the
  dialog and opens the chat at that message.
- Audio messages build a per-chat playlist, auto-advance with `Player.OnEnd`,
  and expose previous/next controls in the full player. Voice/audio messages
  support 0.5×/1×/1.5×/2× playback speed with pitch
  preservation, persisted in `audio_speed`; the speed is applied to inline and
  full-player instances. They play inline in their bubble: a play/pause button, a
  seekable waveform for voice messages (decoded from Telegram's bit-packed
  5-bit samples, with a deterministic fallback) or a progress bar for audio,
  timestamps and download/error states. Downloading and decoding run off the
  main thread, through `mygo/audio` decoders (MP3, Vorbis, FLAC, AAC, AIFF,
  MP4); starting another message stops the previous player, and the context
  menu can open the larger player dialog for the same message.
- Video messages open a full-window `ui.DialogBase`; a loopback HTTP server
  streams `upload.getFile` bytes through `StreamMedia` into the system media
  player, supports HTTP Range requests for seeking, and falls back to a full
  download when streaming is unavailable. The downloaded bytes feed
  `ui/video.OpenData`, with a play/pause button, a position slider, timestamps
  and Space as a shortcut. Closing the dialog closes the player and drops its
  data.
- The photo viewer is a `ui.DialogBase` over the window: a fixed header (name,
  date, counter, previous/next, zoom, save, close) and a scrollable canvas. The
  image is decoded at 1600 px, fitted to the window at 100%, then scaled by a
  `viewerZoom` signal; a `ui.ScrollState` pans the zoomed image and is centered
  after each zoom step. Left/Right, `+`/`-`/`0` and Ctrl+S are overlay
  shortcuts. Clicking a photo bubble or its **View photo** menu item opens the
  viewer with the photo messages of the current history; a message with a
  `GroupedID` restricts previous/next to its album, while standalone photos move
  through the loaded chat photos.
- Theme colors are `s.LightDark(light, dark)`, so switching the window theme
  repaints without a custom palette signal. `Theme.Font` is "Open Sans" with
  the system fallback. Chat backgrounds are local gradient presets selected by
  `chat_background`; a dynamic style attr follows the config signal. `ui_scale`
  maps to `Context.SetZoom` for 90–125% interface scaling.

## Search

`tg.SearchMessages` calls `messages.searchGlobal` with the empty message filter
and the first 50 results, absorbing the returned users/chats before parsing so
each result already carries its peer and sender keys. `tg.SearchChat` uses
`messages.search` with the selected peer and the same parsing path. The UI
debounces the query by 350 ms, ignores responses whose query or scope is no
longer current, and renders one signal-backed result list.
Result previews use `ui.RichText` to highlight query matches in the accent
color. Filters map to `InputMessagesFilterEmpty/Photos/Video/Document/URL`. Paging
keeps a cursor per scope: the `messagesSlice.next_rate`, the last message's peer
(`offset_peer`) and ID, or the last date when no rate is given. New searches
bump a sequence so late responses cannot overwrite a newer query or filter; the
UI appends and de-duplicates pages by peer+message ID.

Message updates include `updateMessageReactions`; it carries the peer, message
ID and `messageReactions`, which are converted to emoji/count/chosen chips and
posted to the UI thread.

Opening a result loads context with `messages.getHistory` around the target
(`OffsetID: target+1`, `AddOffset: -20`) and replaces that history with the
returned window. The history is marked unprimed, so closing and reopening the
chat reloads the latest page; scrolling to the target happens after the list
rebuilds. While the context is shown, a `jumpContext` signal drives a banner
with the search query and a “Back to latest” action; returning clears the
highlight state and requests the newest page, and late context responses are
ignored. Query matches in message text are split into `ui.RichText` runs and
filled with `theme.SearchHighlight`, composing with links, bold, code and
other entities. A target that has since disappeared shows the surrounding
context plus a toast.

## Media

`internal/media.Store` is a two-level cache:

- disk: `$XDG_CACHE_HOME/graem/media/<sha1(location)>`, written atomically;
- memory: bitmap signals keyed by location and target side, evicted after 160
  entries; old disk files are cleaned after 30 days or when over 1 GB.

`tg.Download` maps a model media location to
`InputPhotoFileLocation`, `InputDocumentFileLocation` or
`InputPeerPhotoFileLocation` and streams it with gotd's downloader. Attachments
use gotd's uploader and `message.Sender` (`UploadedPhoto` / `File`).

Automatic downloads are decided in `internal/ui/autodownload.go` from the
config's per-chat-type and per-media-type switches, the size limit and
`mygo.Network`'s metered flag. Photos that the rules deny use
`media.Store.GetLazy` and download when tapped; videos, audio and files are
fetched once per message in the background with `media.Store.Bytes`, which
also feeds the manual viewers from the same cache.

Location and venue bubbles load a static map through `internal/maps`: tiles
come from OpenStreetMap with an identifying User-Agent, are cached under
`$XDG_CACHE_HOME/graem/maps`, and are composited into a 320×120 preview with
Web-Mercator math. The bubble shows the required attribution and opens the
coordinate in the system browser when clicked.

The emoji panel's Stickers tab loads `messages.getAllStickers`, then each
chosen set with `messages.getStickerSet`; stickers show document thumbnails
through the media cache and are sent with `messages.sendMedia` and
`inputMediaDocument`. The set list and each set's documents are cached in
SQLite; the panel renders the cached copy immediately and refreshes it from
the network in the background, so it stays usable offline and picks up new
file references when online. Each set tab has a context menu that uninstalls
the set through `messages.uninstallStickerSet` and drops its cached documents.
The sticker search field debounces input and calls `messages.searchStickers`,
rendering document results in the same grid.
The GIFs tab loads `messages.getSavedGifs` and sends a clicked document with
`messages.sendMedia` using an `InputMediaDocument` reference; its context menu
can unsave a GIF through `messages.saveGif` and restores the tile if that fails.

Inline mode: a draft that starts with `@username query` triggers
`messages.getInlineBotResults` after a 300ms debounce; results appear in a
popover above the composer, and choosing one calls
`messages.sendInlineBotResult` with its query ID and result ID.

Search keeps up to ten recent queries in the config and shows them when the
global search field is empty. While typing, `localSearchSuggestions` ranks
cached peers by name, username or phone and offers the first five as
chats/contacts before server results arrive; this works offline.

Chat export runs in `internal/ui/export.go`: `Client.ExportHistory` pages
`messages.getHistory` until the chosen date range ends, then the UI writes a ZIP
with `messages.html` or `messages.json`, `contacts.csv` and optional media
entries, downloading media with the same progress-aware client path.

Saved downloads get a `<file>.graem.json` sidecar with peer, message, MIME and
size metadata. The Files window in `internal/ui/files.go` scans
`<data>/downloads`, verifies each sidecar, groups entries by chat, and offers
open, reveal and delete; files without a sidecar appear under "Other files".

The downloads window tracks explicit saves as `DownloadTask` values in
`internal/ui/downloads.go`. `tg.DownloadWithProgress` reports gotd's byte
progress, throttled to UI updates; tasks can be canceled, retried, opened with
`mygo.Shell.OpenPath` or revealed in the file manager. Downloads continue if
the window is closed and are cleared on logout.

The photo and video viewers, and Settings, are child windows with native UI,
not overlays: `internal/app` implements the UI's `OpenWindow` hook with
`mygo.NewWindow`, passing the main window as parent, and each window builds a
separate `ui.View`. Their native title bars are hidden; a transparent top row
with `DragWindow` carries the title and close control and keeps the window
movable. Viewer signals are shared with the main window, so navigation, zoom,
playback position and window close stay in sync; Settings mounts its profile,
proxy, passcode and cloud-theme dialogs in its own window.

Cloud wallpaper files decode off the UI thread and are posted as bitmaps when
ready.

Animated TGS stickers are rendered by tlottie, a Rust Lottie renderer with
SIMD backends. Its source is vendored in `third_party/tlottie`, the package
there names the crate in `mygo-plugin.json`, and `mygo native build -target
host` produces `libtlottie.so`/`.dylib`/`.dll`. `github.com/egoist/mygo/ffi`
binds `tlottie_new`, `tlottie_render`, `tlottie_drop` and the accessors with
purego, so no cgo is involved. `internal/tgs` decodes the gzip JSON, renders
premultiplied RGBA8 frames on the decoder goroutine and feeds them to
`ui.VideoPlayer`, whose native painter draws them; the frame buffer is reused
between calls because the player copies each frame.

## Storage

Each authorized account gets `data/accounts/<self_id>/cache.db`. The file is
created with mode `0600`, uses WAL, and starts with `PRAGMA user_version = 6`
(the schema version in `meta`). It is a pure-Go SQLite database
(`modernc.org/sqlite`), so Linux, macOS and Windows builds need no cgo.
`data/account.json` (also `0600`) stores the last user id and display name so
startup can find the database before the network is available; it contains no
session key or message data.

The relational schema is a projection of tdesktop's in-memory data model. It
is not binary-compatible with tdesktop's encrypted `tdata` binlog; the goal is
the same entities and fields, not the same file format.

| Tables | tdesktop counterpart |
|---|---|
| `peers`, `peer_usernames` | `PeerData`, `UserData`, `ChatData`, `ChannelData` (id, access hash, names, phone, photo, last seen, flags, usernames) |
| `contacts` | `UserData::isContact` / `mutualContact` and the contact list |
| `dialogs` | `Dialogs::Entry` / `History` (unread/read inbox, top message, pin, mute, TTL, folder, notification settings) |
| `messages`, `message_entities` | `HistoryItem` and `TextWithEntities` (text, date, edit date, reply, forward, state, TTL, service flag, structured service action, formatted ranges) |
| `photos`, `documents`, `message_media` | `PhotoData`, `DocumentData`, `Media` (file references, dimensions, mime, size, spoiler, thumb, voice waveform) |
| `drafts` | `Data::Draft` (text, entities, reply, edit target) |
| `sticker_sets`, `sticker_docs` | `StickerSet`, `DocumentData` for installed stickers (access hashes, file references, emoji, thumb sizes, order) |
| `custom_emoji_docs` | `DocumentData` for custom emoji used in reactions |
| `messages.reactions_json`, `translation*` | reaction counts/chosen/custom document IDs, cached translation text/language/show state |
| `meta` | local schema/account metadata |

Write path:

- `Open` prepares the schema and starts one writer. The UI's `Store` interface
  (`PersistPeers`, `PersistDialogs`, `PersistMessages`, ... ) enqueues clones or
  values; it never blocks the main thread on disk I/O.
- The writer drains a 256-entry queue every 5 seconds or when full, wrapping
  each batch in one transaction. `Close` drains pending jobs.
- Messages are keyed by `(peer_kind, peer_id, msg_id)`; peers are upserted
  before messages so foreign keys cascade. Deleting a chat removes its peer and
  all dependent rows; clearing history keeps the peer and dialog.

Read path:

- `LoadSnapshot` returns peers, dialogs and drafts both for the pre-network
  cached preview and after login. The UI merges
  it with the network dialogs, keeping cached `LastText`/`LastDate` when they
  are newer than the dialogs just fetched, without overwriting live unread
  counters or signals.
- `CachedMessages` runs in `openChat` before `messages.getHistory`, so the last
  conversation renders immediately; the latest server page then replaces the
  cache. Only opened chats have messages cached, matching a lazy cache.
- Media rows are joined back into `model.MediaLocation`, so cached photo and
  file cards can redraw (and download) without a round trip.
- Sticker sets and documents load through `CachedStickerSets` and
  `CachedStickerSet`; the UI shows them at once, then refreshes the list and
  selected set from Telegram, persisting the new file references.
- Message reactions are stored as JSON with each message; custom-emoji
  documents are cached through `CachedCustomEmoji`, so reaction chips can
  render after a restart with no network.

## Settings and proxy UI

Settings > Privacy and Security loads `account.getPrivacy` for last seen,
profile photo, calls, phone number, group invites, voice messages and forwards;
each row writes one of everybody/contacts/nobody back through
`account.setPrivacy`. The row menu's **Manage exceptions** dialog edits the
`allowUsers`/`disallowUsers` rules with contact checkboxes; sending a base rule
also sends both exception lists, and conflicting allow/never selections drop
the allow entry. The reads and writes run in goroutines and show an error
with retry rather than blocking the settings window.

Settings > Privacy and Security also reads `account.getPassword` for the
Telegram two-step verification state and updates the cloud password through
gotd's SRP `auth.UpdatePassword` helper, with the current password checked
before a change.

Group/channel info exposes **Invite link**, exported through
`messages.exportChatInvite` and copied from a dialog.

Settings > Devices lists active sessions from `account.getAuthorizations`, marks
the current one and signs out another device through
`account.resetAuthorization`, or all others at once. The list loads and the
actions run in goroutines.

Settings > Data and Storage shows the media-cache size and file count, the
message-cache database size, a **Clear media cache** action that removes cached
photos, stickers, voice and video files while keeping saved downloads, and a
**Compact** action that runs SQLite `VACUUM` on the message cache. Both scans and
the actions run in goroutines so the settings window stays responsive.

Settings > Advanced also imports/exports contacts as CSV (header
`first_name,last_name,phone,username`); import reuses `contacts.importContacts`,
and export writes the cached contact peers with mode `0600`.

Settings > Advanced has a tdesktop-style **Connection** section. Its
**Connection type** row shows the detected or manual proxy and opens a dialog
with five choices:

- **Disable proxy** and **Use system proxy settings** apply immediately, save
  `proxy_mode` and restart the Telegram client.
- **Manual proxy** shows a SOCKS5/HTTP selector, host, port, username and
  password. **Save** validates and normalizes the endpoint through
  `systemproxy.Manual`, writes the fields to the 0600 config file, keeps the
  password out of logs, and reconnects.
- **Automatic (PAC)** accepts an HTTP(S) URL or a local script path, stores it
  as `proxy_pac_url`, and reconnects through `systemproxy.PAC`. The PAC script
  runs in goja with the standard helper functions (`dnsDomainIs`,
  `shExpMatch`, `isInNet`, date/time ranges and DNS helpers); each Telegram
  dial evaluates `FindProxyForURL`, tries the returned proxies in order and
  falls back to `DIRECT`.
- **Import link or QR** parses `t.me/socks`, `t.me/proxy`, `tg://socks` and
  `tg://proxy` links (gozxing decodes QR images) and fills the matching manual
  or MTProto form for review; nothing is applied until Save.
- **MTProto proxy** accepts a host, port and a 16-byte secret in hex or base64
  (including the `dd`/`ee` prefixes and fake-TLS secrets), stores the fields in
  `proxy_mtproto_*`, and reconnects through gotd's `dcs.MTProxy` resolver with
  `dcs.Prod()`. The secret remains in the 0600 config file and is never logged.
  The form and options scroll inside the dialog while **Detect again** and the
  actions stay fixed at the bottom.

The dialog follows tdesktop's proxy box wording and immediate application.
The About page lists the main keyboard shortcuts; the root view registers them
in `registerShortcuts` (chat/global search, attach, edit last message, mark
unread, settings, chat switching and Escape handling). Chat and chat-list
context menus show matching accelerator labels where tdesktop has one. The
message and album menus can forward the selected messages to Saved Messages
(and show the same action for a single message).

System-proxy changes are watched only in `system` mode; `manual` uses the saved
endpoint, `pac` uses the saved script, `mtproxy` uses gotd's MTProxy resolver
and `disabled` dials directly. GNOME, macOS and Windows auto-config URLs are
detected as PAC scripts in `system` mode. `systemproxy.Proxy` serves SOCKS5,
HTTP CONNECT and PAC selection; MTProto proxies bypass it and supply their own
resolver to the Telegram client.

## Configuration and logging

No secrets are compiled in. `api_id`/`api_hash` come from the environment or
the config file, and environment-sourced values are not written back when the
settings UI saves. The session and update state live under the data directory,
with mode 0600 for the session.

A MyGo tray icon offers **Show Græm** and **Quit**; its generated 32 px PNG is
a template icon, so macOS and dark taskbars tint it. Tray creation failure is
only logged, never fatal.

Desktop notifications are posted through MyGo when the window is unfocused and
notifications are enabled; `notification_sound` plays a generated two-tone sound
through `mygo/audio` before the system notification. Per-chat mute durations,
message previews and sound are stored in the dialog cache and pushed with
`account.updateNotifySettings`; `updateNotifySettings` keeps them in sync.

zap writes JSON to a rotating file and a console encoder to stderr. gotd gets a
`logzap` bridge named `gotd`. Graem itself never logs passcodes, login codes or
auth keys.

## Testing

- Pure model tests cover grouping, date/unread rows, dialog order and
  pending-message order.
- TL conversion tests cover messages, entities, replies, documents and services.
- QR image tests check the non-broken PNG encoder.
- `ui.NewTester` headless tests cover the config page, phone flow, QR screen,
  main chat rendering, Enter-to-send, cached-message load, offline cached
  account preview, settings, manual proxy entry, theme persistence, photo
  viewer albums, grouped album bubbles, paged and filtered global/chat search
  with jump-to-message, the forward picker, multi-select batch actions, profile
  editing, contact add/edit/delete, Archive and read-only custom folders.
- `internal/app` tests cover the account metadata file (round trip, `0600`) and
  the fallback self peer used for offline startup.
- `internal/store` tests round-trip peers, contacts, dialogs, drafts, messages,
  entities, media and deletes through a temporary SQLite database, including
  cache warm-up.
- `just check` runs formatting, vet, all tests and a production build.

The environment used for development may not reach Telegram; real login is a
manual step that needs credentials and a phone. GUI behavior is otherwise
covered by the headless tests and screen captures.

## Extending

- New RPC features belong in `internal/tg`; return model data/events and post
  them to the UI.
- New data belongs in `internal/model` with a signal for what changes; keep a
  registry pointer stable so views can bind to it.
- New screens belong in `internal/ui`; a narrow, testable service interface for
  backend actions keeps them independent of gotd.
- Folders/in-chat search/media viewer/voice calls can be layered on
  without changing the authentication or threading model.
