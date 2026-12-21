# Graem roadmap

M1 is the usable core client described in the README. The following milestones
close the gap with tdesktop in layers, without changing the architecture:
`tg` (network) → `model` (registry) → `ui` (views).

## M2 — chat completeness

- Passkey login.
- Full offline cache parity with tdesktop: sticker/trusted-peer sets and file locations (the cache already supports startup with the last account, dialogs, folder tabs, notes, forum topics and recent searches).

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

- Voice waveforms are generated locally from the message ID rather than coming
  from Telegram's waveform data.
- Info panel is a third column/overlay rather than the full tdesktop
  section-stack implementation.
- Settings cover the core account/notification/chat/advanced pages, not every
  tdesktop section.
- The session and cache are encrypted; without a passcode the cache key file sits beside the database. Account switching is disabled while a session passcode is set. Manual proxy credentials are stored in the 0600 config file.
- The cache covers peers, contacts, dialogs, opened-chat messages, media references, drafts, sticker sets/documents, message reactions, translations and custom-emoji documents, and can show the last account before the network connects. It does not yet mirror tdesktop's trusted-peer store, which is payment-only.
- Multi-select supports forward/copy/delete, including forwarding to Saved
  Messages from the picker. Scheduled messages can be rescheduled, repeated,
  and have their media replaced or added.
