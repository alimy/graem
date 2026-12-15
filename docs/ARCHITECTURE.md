# Graem architecture

Graem mirrors the useful boundaries of tdesktop without copying its code:

```
main.go
  internal/app       window, notifications, wiring
  internal/ui        MyGo native views (main-thread only)
  internal/model     session registry and chat-row model (main-thread only)
  internal/media     media disk cache and bitmap signals
  internal/systemproxy system proxy detection and SOCKS/HTTP tunnels
  internal/tg        gotd client, auth, updates and RPC
  internal/theme     tdesktop palette, metrics, colors
  internal/i18n      English / Simplified Chinese strings
  internal/config    JSON settings, XDG paths, env overrides
  internal/logging   zap + lumberjack + gotd logzap bridge
```

The dependency direction is `ui -> model`, `ui -> media`, `app -> ui/tg`, and
`tg -> model` (it builds model data; it never imports the UI). `model` does not
know about gotd. This keeps the network layer replaceable and the views
testable with a fake service.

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

After success:

1. `Client.Self` gives the logged-in user.
2. The UI receives `OnReady` and switches to the main screen.
3. `updates.Manager.Run` starts with a persistent state file.
4. `messages.getDialogs` loads the first 100 conversations.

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
`model.Registry` and wakes fine-grained signals.

Sending is optimistic: the UI appends a message with `StatePending` and a
negative ID, then `SendText` sends with a random ID. `updateMessageID` replaces
the pending ID with the server ID; the server message update then fills in the
real date/media. If a server message arrives before the ID mapping, the pending
message with the same text and reply is removed to avoid a duplicate.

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
Message rows carry a group position (`Single/First/Middle/Last`) computed with
tdesktop's rule: same sender, same day, no service message, and less than 15
minutes apart. Avatars appear at the bottom of a group, sender names at the top
of a group in group chats. `Run` rows are rebuilt on edits, deletions and day
changes; a state-only change just bumps `Message.Rev`.

## UI

Views are written once and follow signals.

- The root view switches between the config-missing page, authentication and
  the main screen. The main screen is a sidebar plus a chat area, with the info
  panel as a third column on wide windows and as a replacement on narrow ones.
- The chat list is a fixed-height `ui.List` (62 DIP rows), with the selection
  bound to `App.Selected`. A `ui.Watch` opens the selected conversation.
- The message list is a variable-height `ui.List` over `History.RowsSig`, with
  `FollowEnd`. Only visible rows are built; rows read peer/message signals so
  avatars and ticks update without rebuilding the list.
- Bubbles use the tdesktop palette (`s.LightDark` pairs), 16 DIP corners with
  6 DIP attached corners, 430 DIP maximum width and 11/8 DIP padding. Text
  entities become `ui.RichText` runs; links become `ui.Link`.
- The composer is a `ui.TextArea` (1–8 lines), Enter/Shift+Enter handling via
  `OnTextKey`, an emoji popover, attachment picker and circular send button.
- Theme colors are `s.LightDark(light, dark)`, so switching the window theme
  repaints without a custom palette signal. `Theme.Font` is "Open Sans" with
  the system fallback.

## Media

`internal/media.Store` is a two-level cache:

- disk: `$XDG_CACHE_HOME/graem/media/<sha1(location)>`, written atomically;
- memory: bitmap signals keyed by location and target side, evicted after 160
  entries; old disk files are cleaned after 30 days or when over 1 GB.

`tg.Download` maps a model media location to
`InputPhotoFileLocation`, `InputDocumentFileLocation` or
`InputPeerPhotoFileLocation` and streams it with gotd's downloader. Attachments
use gotd's uploader and `message.Sender` (`UploadedPhoto` / `File`).

## Settings and proxy UI

Settings > Advanced has a tdesktop-style **Connection** section. Its
**Connection type** row shows the detected proxy and opens a dialog with
**Use system proxy settings** and **Disable proxy**, the detected proxy address,
and **Detect again**. Selecting a mode saves `proxy_mode` and restarts the
Telegram client; the dialog follows tdesktop's proxy box wording and immediate
application.

## Configuration and logging

No secrets are compiled in. `api_id`/`api_hash` come from the environment or
the config file, and environment-sourced values are not written back when the
settings UI saves. The session and update state live under the data directory,
with mode 0600 for the session.

zap writes JSON to a rotating file and a console encoder to stderr. gotd gets a
`logzap` bridge named `gotd`. Graem itself never logs passcodes, login codes or
auth keys.

## Testing

- Pure model tests cover grouping, date/unread rows, dialog order and
  pending-message order.
- TL conversion tests cover messages, entities, replies, documents and services.
- QR image tests check the non-broken PNG encoder.
- `ui.NewTester` headless tests cover the config page, phone flow, QR screen,
  main chat rendering, Enter-to-send, settings and theme persistence.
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
- Folders/topics/search/media viewer/voice calls can be layered on without
  changing the authentication or threading model.
