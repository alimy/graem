# Graem roadmap

> Full tdesktop feature inventory, per-feature status and the aligned gap plan live in [../FEATURES.md](../FEATURES.md).
> Payment/commercialization development (beyond existing Stars invoice/balance maintenance) is currently deferred by request.

M1 is the usable core client described in the README. The following milestones
close the gap with tdesktop in layers, without changing the architecture:
`tg` (network) → `model` (registry) → `ui` (views).

## M2 — chat completeness

- Passkey login.
- Full offline cache parity with tdesktop: sticker/trusted-peer sets and file locations (the cache already supports startup with the last account, dialogs, folder tabs, notes, forum topics and recent searches).

## M2.5 — tdesktop message rendering parity

Reference behaviour is taken from tdesktop:

- Service messages: `history/view/history_view_service_message.cpp`,
  `history/history_item.cpp` (`setServiceMessageByAction`),
  `history/history_item_components.h` (`HistoryServiceData::textLinks`).
- Peer links: `data/data_peer.cpp` (`PeerClickHandler`),
  `window/window_session_controller.cpp` (`showPeer`, `showPeerByLink`).
- Message/media layout: `history/view/history_view_message.cpp`,
  `history/view/media/history_view_media_common.cpp`,
  `history/view/media/history_view_photo.cpp`,
  `ui/grouped_layout.cpp`.

Current gaps found in the audit:

- Service messages are stored as `ServiceKind` plus an English `ServiceText`;
  joined/added and left/kicked are not distinguished and links are lost.
- `photoView` uses a fixed 430×430 box with `Cover`, a 220×160 tiny-image
  fallback and no caption-driven widening or blurred backdrop; albums use a
  fixed 2/3-cell grid.
- Peer links from service text are not rendered as clickable targets.

### Phase 0 — baseline fixtures and tdesktop audit

- Capture representative tdesktop screenshots for service messages and every
  media subtype; record sizes, padding, corner ownership and link hit areas.
- Build equivalent Graem fixtures (joins, leaves, kicks, invites, community
  joins, migrations, photos, albums) and turn them into golden tests.
- Keep this phase read-only: no renderer rewrite until the inventory is
  complete, so later diffs can be checked against the baseline.

### Phase 1 — structured service actions

- Replace the current string-only `ServiceKind`/`ServiceText` with a typed
  service action model carrying the actor, affected users, target peer,
  invite/community peer and link ranges.
- Parse all join/leave-related actions separately instead of inferring text:
  `ChatAddUser` (single user equal to sender → joined; otherwise added),
  `ChatDeleteUser` (removed user equal to sender → left; otherwise kicked),
  `ChatJoinedByLink`, `ChatJoinedByRequest`, `ChatJoinedViaCommunity`,
  `ChatCreate`, `ChannelCreate`, `ChatMigrateTo` / `ChannelMigrateFrom`.
- Keep a human-readable fallback and persist the structured action in the
  SQLite message cache so cached service messages render identically after a
  restart.

Status: typed model, action parsing and SQLite round-trip are implemented;
joined/left versus added/kicked text is now localized. Peer-link rendering and
navigation land in Phase 2.

### Phase 2 — service bubble rendering and peer links

- Rebuild the service message renderer after `ServicePreMessage`: centered
  pill/bubble, tdesktop paddings and corner rounding, optional action icon or
  media, one/two-line text and link runs.
- Support clickable user, group, channel, community and invite links in
  service text; hover cursor, tooltip and accessibility labels.
- Clicking a user link opens the existing user info/profile. Clicking a
  group/channel/community link opens the chat preview page; if the peer is
  inaccessible or not joined, show its public preview instead of a dead end.
- Reuse the same link resolver for `t.me` links, mentions and service text so
  routing stays consistent.

Status: Phase 2 currently renders the service bubble with clickable actor,
user, community and migration links; group/channel links open the existing chat
or info surface. The dedicated preview and join flow is Phase 3.

### Phase 3 — chat preview and join flow

- Add a chat preview view for groups/channels/communities showing avatar,
  title, username, member count, description, latest public messages and a
  **Join** action when appropriate.
- Match `SessionController::showPeer`: already-joined public chats open the
  chat, user/community links open profile/info, private inaccessible channels
  show the preview/toast instead of navigating to an empty history.
- After joining, transition to the chat and refresh dialogs and history.
- Cover service-link navigation, back navigation, cached peers and offline
  fallbacks with tests.

Status: public preview/join and invite-hash previews are implemented,
including recent public messages and a temporary dialog while updates land.
Request-required invites are handled; remaining work is limited to community
edge cases and richer join-request status.

### Phase 4 — image and album parity

- Port tdesktop's `Photo` sizing rules to `photoView` instead of the current
  fixed 430/220 fallback:
  - desired size capped at 430×430;
  - bubble photo min width 200 DIP, min height 100 DIP;
  - preserve aspect, cap width and height to the available width, and use
    tdesktop's less-crop height adjustment when a caption widens the bubble;
  - captions may widen the media up to `msgMaxWidth` (430 DIP).
- Match image painting: rounded mask per bubble corner, optional blurred
  backdrop when the image aspect does not fill the cell, consistent
  thumbnail/progressive loading, download/progress state, spoiler/TTL badge
  hooks, and selection overlay.
- Replace the fixed 2/3-cell album grid with tdesktop's `Ui::GroupedLayout`
  (`layoutTwo`, `layoutThree`, `layoutFour`, complex fallback), including
  aspect-ratio thresholds, spacing, corner ownership and 1–10 item layouts.
- Verify square, portrait, landscape, tiny and very large images, with and
  without captions, plus 1–10 item albums against tdesktop screenshots.

Status: photo sizing, caption-driven minimum width, blurred backdrop, grouped
corner ownership, the full complex layout for 5–10 items, spoiler reveal for
photos/videos/albums, cached thumbnail previews behind unrevealed spoilers,
selection click overlays and TTL footer badges are implemented.

### Phase 5 — bubble/media mechanism audit

- Inventory every tdesktop `HistoryMessage`/`HistoryView::Media` subtype against
  the current renderer and record gaps:
  - text, entities, mentions/hashtags, replies, forwards, via-bot, edited,
    views, pinned, TTL, reactions, translations;
  - photo, video, GIF/APNG, voice/audio, file, sticker, poll, todo, location,
    venue, contact, web page/link preview;
  - dice, game, invoice/payment, call, giveaway, story mention, premium/gift,
    unsupported and service-box items.
- Prioritize gaps that affect ordinary chats first; premium/payment/call/story
  items can land with the corresponding M3 milestone.
- Align max width, avatar skip, caption placement, media-above/below-text,
  grouped bubble rounding, timestamps, hover/selection overlays and context
  menus with tdesktop's `HistoryMessage` layout rules.
- Add golden screenshots and regression tests for each supported subtype.

Status: web page/link preview cards now cover URL, site name, title,
description, optional photo/document thumbnail and external/Telegram URL
routing. Dice, bot-game, invoice and giveaway cards are implemented and
cached; story-mention cards open the story viewer via `stories.getStoriesByID`
(photo/video viewer reuse), premium-gift service messages render priced cards,
and invoice/paid-media cards support Telegram Stars payment plus in-place
paid-media unlock updates. Non-Stars payment forms, payment-verification
web flows and actual call controls remain; call service status text is
implemented.

### Phase 6 — rollout and guardrails

- Keep all network/DB work off the UI thread; service parsing and preview
  resolution run in goroutines and post results.
- Add performance tests for long chats with mixed service/media messages and
  image/album scrolling.
- Update README, ARCHITECTURE and this roadmap as each phase lands.

## Next development queue (tdesktop parity)

Priorities are ordered by user-visible impact on ordinary chats, then by
account/platform completeness.

### P0 — finish the current message stack

1. Complete `Phase 4`: exact grouped-photo corner ownership, the full
   `GroupedLayout` complex path for 5–10 items, less-crop caption tests and
   spoiler/selection overlays. Status: implemented, including cached blurred
   spoiler thumbnails and TTL footer badges.
2. Complete service-message rendering: optional action icons/media, request-
   to-join status, community resolution and offline fallbacks. Status:
   implemented, including cached community peers emitted with history/updates,
   localized unknown-peer fallbacks and unavailable-preview handling off cache.
3. Finish ordinary-chat media cards: premium-gift service cards, paid-media
   purchase state, invoice payment entry points and story viewer entry. Status:
   implemented for Telegram Stars payments (`payments.sendStarsForm`), paid
   media unlock updates and gift cards; non-Stars card checkout and
   verification web flows remain.
4. Expand the context menu/keyboard map and accessibility labels for every
   supported message subtype. Status: text spoiler reveal, message
   view/forward counters, group default-permission and slow-mode editing are
   implemented; album/service menus now include media
   view/save/pin/reply navigation, service copy/delete, select-all/copy-selected
   and Alt+Up/Down chat switching shortcuts, focusable labelled bubbles and
   media-type accessibility labels; further tdesktop menu parity (keyboard
   context menus across every custom surface and remaining subtype-specific
   actions) stays open.

### P1 — chat and group functionality

5. Group/channel administration: invite-link management, join-request list,
   administrator permissions, members and discussion/comments links. Status:
   multi-link creation/editing/revocation/deletion, name/limit/expiry fields,
   current-link export/copy, all-admin filtering, approval-required links,
   join-request handling, linked discussion chats and a full admin-rights
   editor (posts/edits, topics, stories, anonymous, add-admins, direct
   messages, ranks/linked peers/welcome messages) are implemented.
6. Profile completeness: shared media tabs (media/files/links/voice/audio),
   the square avatar crop editor (zoom, drag, 512px JPEG), save-time
   `account.checkUsername` availability checks, user block/unblock, blocked-
   list sync, send-message, copy username/link/phone and `account.reportPeer`
   spam reporting are implemented.
7. Media playback parity: video streaming instead of full download, audio
   queue and waveform/seek/volume persistence. Status: 0.5–2× audio speed,
   per-chat audio queue, loopback video streaming with HTTP Range seeking and
   persisted playback volume are implemented.
8. Active call UI and call service controls. Status: outgoing/incoming call
   signaling through gotd `telegram/calls`, active call window (calling/
   connecting/connected timer, mute toggle, accept/decline/end), header/info
   call buttons and call-back action on phone-call service messages are
   implemented; microphone/speaker RTP engines and group-call join media
   remain.

### P2 — account, platform and M3 features

9. Passkey login, recovery email and trusted-peer/offline-cache parity.
   Status: passkey listing/removal (`account.getPasskeys`/`account.deletePasskey`)
   and login/recovery-email/pending-email status in the two-step dialog are
   implemented; passkey WebAuthn registration/login and in-app recovery-email
   change confirmation remain, as does trusted-peer store parity.
10. Stories viewer/posting/reactions, mini apps/web views, payments/Stars,
    Premium, gifts, TON and Business pages. Status: story viewer entry and
    quick ❤️ story reaction (`stories.sendReaction`) and photo story posting
    (`stories.sendStory`, caption/pin-to-profile), peer active-story viewer
    (`stories.getPeerStories`) and story archive listing/view/delete
    (`stories.getStoriesArchive`/`stories.deleteStories`), plus story read/view
    receipts (`stories.readStories`/`incrementStoryViews`) and archive
    pin/unpin (`stories.togglePinned`) and emoji reaction menu/own-story delete
    from the viewer are implemented; a Stars/Premium settings page shows live
    balance, transaction history and Premium promo periods
    (`payments.getStarsStatus`/`help.getPremiumPromo`); inline bot keyboards
    render URL/WebApp/callback/copy buttons, callbacks call
    `messages.getBotCallbackAnswer` and WebApp buttons open an untrusted
    embedded mygo WebView window (inline keyboards and reply keyboards with
    send-text/WebApp buttons); Stars page also lists TON balance, top-up
    options and Premium bot-URL open actions; a Business settings page lists,
    creates, copies and deletes business chat links
    (`account.getBusinessChatLinks`/`createBusinessChatLink`/`deleteBusinessChatLink`).
    Video stories, richer Business automation pages and Telegram WebApp JS
    bridge/real purchase execution remain.
11. Packaging for Linux/macOS/Windows, signing, auto-update and a full
    tdesktop-style accessibility/keyboard audit.


## M3 — communication and platform

- One-to-one voice/video calls, group calls and screen sharing.
- Stories: viewer, posting, reactions and archives.
- Mini apps/web views, payments and Stars.
- Premium, gifts, TON, Business pages and giveaways.
- Packaging for Linux/macOS/Windows, code signing and auto-update.
- Full tdesktop context menus, keyboard map and accessibility polish.
- Paid reactions are not rendered; standard and custom-emoji reactions and
  inline custom-emoji entities are supported with static thumbnails.

## Known M1 simplifications

- Info panel is a third column/overlay rather than the full tdesktop
  section-stack implementation.
- Settings cover the core account/notification/chat/advanced pages, not every
  tdesktop section.
- The session and cache are encrypted; without a passcode the cache key file sits beside the database. Account switching is disabled while a session passcode is set. Manual proxy credentials are stored in the 0600 config file.
- The cache covers peers, contacts, dialogs, opened-chat messages, media references, drafts, sticker sets/documents, message reactions, translations and custom-emoji documents, and can show the last account before the network connects. It does not yet mirror tdesktop's trusted-peer store, which is payment-only.
- Multi-select supports forward/copy/delete, including forwarding to Saved
  Messages from the picker. Scheduled messages can be rescheduled, repeated,
  and have their media replaced or added.
