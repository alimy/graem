# Graem roadmap

M1 is the usable core client described in the README. The following milestones
close the gap with tdesktop in layers, without changing the architecture:
`tg` (network) → `model` (registry) → `ui` (views).

## M2 — chat completeness

- Encrypted session and SQLite cache, plus an optional local passcode.
- Multiple accounts and a saved-session account switcher.
- QR/Passkey login refinements, login email handling and code resend timers.
- Contact notes, bulk import/export and group/channel member management.
- Sender/date/folder search filters.
- Folder creation/editing, folder tags and drag-to-reorder.
- Forums/topics, topic creation and topic tabs.
- Opening t.me message links in-app and rescheduling/editing scheduled messages.
- Full offline cache parity with tdesktop: sticker/folder/trusted-peer sets, search suggestions and file locations (the M1 cache already supports startup when the last account's session is stored).
- Video/voice playback with seek; mixed photo/video album layouts.
- Animated stickers, GIFs and emoji panel categories.
- Wallpapers and cloud themes; font-size and density settings.
- PAC/auto-config scripts, MTProto proxies and connection diagnostics.
- Complete English and Simplified Chinese strings; time/date localization.

## M3 — communication and platform

- One-to-one voice/video calls, group calls and screen sharing.
- Stories: viewer, posting, reactions and archives.
- Polls, checklists, locations, contacts and maps in messages.
- Bot inline results, mini apps/web views, payments and Stars.
- Premium, gifts, TON, Business pages and giveaways.
- Export, auto-download rules, download manager and file archive support.
- Notification sounds, per-chat notification rules, tray integration.
- Packaging for Linux/macOS/Windows, code signing and auto-update.
- Full tdesktop context menus, keyboard map and accessibility polish.

## Known M1 simplifications

- Message tails and sticky date headers are approximated with rounded bubbles
  and centered date pills.
- Voice/audio messages are displayed as cards; playback is M2.
- Info panel is a third column/overlay rather than the full tdesktop
  section-stack implementation.
- Settings cover the core account/notification/chat/advanced pages, not every
  tdesktop section.
- The session file is plain 0600 JSON and the SQLite cache is unencrypted; encryption is M2. Manual proxy credentials are stored in the 0600 config file.
- The cache covers peers, contacts, dialogs, opened-chat messages, media references and drafts, and can show the last account before the network connects. It does not yet mirror tdesktop's sticker, folder, trusted-peer or file-location stores.
- Search does not yet highlight the query or jump back to the newest messages
  from a context window.
- Multi-select supports forward/copy/delete, including forwarding to Saved
  Messages from the picker. Scheduled messages can be listed, sent now or
  cancelled, but not rescheduled or edited.
