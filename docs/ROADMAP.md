# Graem roadmap

M1 is the usable core client described in the README. The following milestones
close the gap with tdesktop in layers, without changing the architecture:
`tg` (network) → `model` (registry) → `ui` (views).

## M2 — chat completeness

- Passkey login.
- Full offline cache parity with tdesktop: sticker/trusted-peer sets and file locations (the cache already supports startup with the last account, dialogs, folder tabs, notes, forum topics and recent searches).
- PAC/auto-config scripts and MTProto proxies.

## M3 — communication and platform

- One-to-one voice/video calls, group calls and screen sharing.
- Stories: viewer, posting, reactions and archives.
- Mini apps/web views, payments and Stars.
- Premium, gifts, TON, Business pages and giveaways.
- Packaging for Linux/macOS/Windows, code signing and auto-update.
- Full tdesktop context menus, keyboard map and accessibility polish.

## Known M1 simplifications

- Message tails and sticky date headers are approximated with rounded bubbles
  and centered date pills.
- Voice waveforms are generated locally from the message ID rather than coming
  from Telegram's waveform data.
- Info panel is a third column/overlay rather than the full tdesktop
  section-stack implementation.
- Settings cover the core account/notification/chat/advanced pages, not every
  tdesktop section.
- The session and cache are encrypted; without a passcode the cache key file sits beside the database. Account switching is disabled while a session passcode is set. Manual proxy credentials are stored in the 0600 config file.
- The cache covers peers, contacts, dialogs, opened-chat messages, media references and drafts, and can show the last account before the network connects. It does not yet mirror tdesktop's sticker, folder, trusted-peer or file-location stores.
- Search does not yet highlight the query or jump back to the newest messages
  from a context window.
- Multi-select supports forward/copy/delete, including forwarding to Saved
  Messages from the picker. Scheduled messages can be rescheduled and repeated;
  replacing their media file is not implemented.
