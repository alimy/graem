PRAGMA user_version = 6;

CREATE TABLE IF NOT EXISTS meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS peers (
    peer_kind         INTEGER NOT NULL,
    peer_id           INTEGER NOT NULL,
    access_hash       INTEGER NOT NULL DEFAULT 0,
    title             TEXT    NOT NULL DEFAULT '',
    first_name        TEXT    NOT NULL DEFAULT '',
    last_name         TEXT    NOT NULL DEFAULT '',
    username          TEXT    NOT NULL DEFAULT '',
    phone             TEXT    NOT NULL DEFAULT '',
    about             TEXT    NOT NULL DEFAULT '',
    note              TEXT    NOT NULL DEFAULT '',
    lang_code         TEXT    NOT NULL DEFAULT '',
    invite_link       TEXT    NOT NULL DEFAULT '',
    date              INTEGER NOT NULL DEFAULT 0,
    version           INTEGER NOT NULL DEFAULT 0,
    members           INTEGER NOT NULL DEFAULT 0,
    last_seen         INTEGER NOT NULL DEFAULT 0,
    photo_id          INTEGER NOT NULL DEFAULT 0,
    photo_dc_id       INTEGER NOT NULL DEFAULT 0,
    photo_stripped    BLOB,
    photo_has_video   INTEGER NOT NULL DEFAULT 0,
    online            INTEGER NOT NULL DEFAULT 0,
    blocked           INTEGER NOT NULL DEFAULT 0,
    is_self           INTEGER NOT NULL DEFAULT 0,
    is_contact        INTEGER NOT NULL DEFAULT 0,
    mutual_contact    INTEGER NOT NULL DEFAULT 0,
    is_bot            INTEGER NOT NULL DEFAULT 0,
    is_verified       INTEGER NOT NULL DEFAULT 0,
    is_deleted        INTEGER NOT NULL DEFAULT 0,
    is_group          INTEGER NOT NULL DEFAULT 0,
    is_channel        INTEGER NOT NULL DEFAULT 0,
    is_forum          INTEGER NOT NULL DEFAULT 0,
    is_support        INTEGER NOT NULL DEFAULT 0,
    is_premium        INTEGER NOT NULL DEFAULT 0,
    is_scam           INTEGER NOT NULL DEFAULT 0,
    is_fake           INTEGER NOT NULL DEFAULT 0,
    updated_at        INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id)
);
CREATE INDEX IF NOT EXISTS peers_username ON peers(username);

CREATE TABLE IF NOT EXISTS peer_usernames (
    peer_kind INTEGER NOT NULL,
    peer_id   INTEGER NOT NULL,
    username  TEXT    NOT NULL,
    PRIMARY KEY (peer_kind, peer_id, username),
    FOREIGN KEY (peer_kind, peer_id) REFERENCES peers(peer_kind, peer_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS contacts (
    user_id    INTEGER PRIMARY KEY,
    contact    INTEGER NOT NULL DEFAULT 1,
    mutual     INTEGER NOT NULL DEFAULT 0,
    first_name TEXT    NOT NULL DEFAULT '',
    last_name  TEXT    NOT NULL DEFAULT '',
    phone      TEXT    NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS dialogs (
    peer_kind          INTEGER NOT NULL,
    peer_id            INTEGER NOT NULL,
    folder_id          INTEGER NOT NULL DEFAULT 0,
    pinned             INTEGER NOT NULL DEFAULT 0,
    unread_count       INTEGER NOT NULL DEFAULT 0,
    unread_mentions    INTEGER NOT NULL DEFAULT 0,
    unread_reactions   INTEGER NOT NULL DEFAULT 0,
    unread_poll_votes  INTEGER NOT NULL DEFAULT 0,
    read_inbox_max_id  INTEGER NOT NULL DEFAULT 0,
    read_outbox_max_id INTEGER NOT NULL DEFAULT 0,
    top_message_id     INTEGER NOT NULL DEFAULT 0,
    last_message_date  INTEGER NOT NULL DEFAULT 0,
    last_message_text  TEXT    NOT NULL DEFAULT '',
    last_message_sender TEXT   NOT NULL DEFAULT '',
    last_message_out   INTEGER NOT NULL DEFAULT 0,
    last_message_kind  TEXT    NOT NULL DEFAULT '',
    muted_until        INTEGER NOT NULL DEFAULT 0,
    notify_silent      INTEGER NOT NULL DEFAULT 0,
    notify_previews    INTEGER NOT NULL DEFAULT 1,
    notify_sound       INTEGER NOT NULL DEFAULT 1,
    ttl_period         INTEGER NOT NULL DEFAULT 0,
    updated_at         INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id),
    FOREIGN KEY (peer_kind, peer_id) REFERENCES peers(peer_kind, peer_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS dialogs_sort ON dialogs(pinned DESC, last_message_date DESC, top_message_id DESC);

CREATE TABLE IF NOT EXISTS topics (
    peer_kind     INTEGER NOT NULL,
    peer_id       INTEGER NOT NULL,
    topic_id      INTEGER NOT NULL,
    title         TEXT    NOT NULL DEFAULT '',
    icon_color    INTEGER NOT NULL DEFAULT 0,
    icon_emoji_id INTEGER NOT NULL DEFAULT 0,
    closed        INTEGER NOT NULL DEFAULT 0,
    pinned        INTEGER NOT NULL DEFAULT 0,
    unread        INTEGER NOT NULL DEFAULT 0,
    top_message   INTEGER NOT NULL DEFAULT 0,
    position      INTEGER NOT NULL DEFAULT 0,
    updated_at    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id, topic_id),
    FOREIGN KEY (peer_kind, peer_id) REFERENCES peers(peer_kind, peer_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS folders (
    folder_id  INTEGER PRIMARY KEY,
    title      TEXT    NOT NULL DEFAULT '',
    emoticon   TEXT    NOT NULL DEFAULT '',
    color      INTEGER NOT NULL DEFAULT 0,
    has_color  INTEGER NOT NULL DEFAULT 0,
    position   INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS drafts (
    peer_kind     INTEGER NOT NULL,
    peer_id       INTEGER NOT NULL,
    text          TEXT    NOT NULL DEFAULT '',
    entities_json TEXT    NOT NULL DEFAULT '[]',
    reply_to_id   INTEGER NOT NULL DEFAULT 0,
    updated_at    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id),
    FOREIGN KEY (peer_kind, peer_id) REFERENCES peers(peer_kind, peer_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS photos (
    photo_id       INTEGER PRIMARY KEY,
    access_hash    INTEGER NOT NULL DEFAULT 0,
    file_reference BLOB,
    dc_id          INTEGER NOT NULL DEFAULT 0,
    date           INTEGER NOT NULL DEFAULT 0,
    width          INTEGER NOT NULL DEFAULT 0,
    height         INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS documents (
    document_id    INTEGER PRIMARY KEY,
    access_hash    INTEGER NOT NULL DEFAULT 0,
    file_reference BLOB,
    dc_id          INTEGER NOT NULL DEFAULT 0,
    date           INTEGER NOT NULL DEFAULT 0,
    mime_type      TEXT    NOT NULL DEFAULT '',
    size           INTEGER NOT NULL DEFAULT 0,
    file_name      TEXT    NOT NULL DEFAULT '',
    duration       INTEGER NOT NULL DEFAULT 0,
    width          INTEGER NOT NULL DEFAULT 0,
    height         INTEGER NOT NULL DEFAULT 0,
    is_voice       INTEGER NOT NULL DEFAULT 0,
    is_video       INTEGER NOT NULL DEFAULT 0,
    is_audio       INTEGER NOT NULL DEFAULT 0,
    is_sticker     INTEGER NOT NULL DEFAULT 0,
    is_round       INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS messages (
    peer_kind      INTEGER NOT NULL,
    peer_id        INTEGER NOT NULL,
    msg_id         INTEGER NOT NULL,
    from_kind      INTEGER NOT NULL DEFAULT 0,
    from_id        INTEGER NOT NULL DEFAULT 0,
    date           INTEGER NOT NULL DEFAULT 0,
    text           TEXT    NOT NULL DEFAULT '',
    is_out         INTEGER NOT NULL DEFAULT 0,
    reply_to_msg_id INTEGER NOT NULL DEFAULT 0,
    edit_date      INTEGER NOT NULL DEFAULT 0,
    pinned         INTEGER NOT NULL DEFAULT 0,
    views          INTEGER NOT NULL DEFAULT 0,
    forwards       INTEGER NOT NULL DEFAULT 0,
    fwd_from       TEXT    NOT NULL DEFAULT '',
    post_author    TEXT    NOT NULL DEFAULT '',
    grouped_id     INTEGER NOT NULL DEFAULT 0,
    service        INTEGER NOT NULL DEFAULT 0,
    service_kind   TEXT    NOT NULL DEFAULT '',
    service_text   TEXT    NOT NULL DEFAULT '',
    service_action_json TEXT NOT NULL DEFAULT '',
    ttl_period     INTEGER NOT NULL DEFAULT 0,
    state          INTEGER NOT NULL DEFAULT 0,
    random_id      INTEGER NOT NULL DEFAULT 0,
    reactions_json TEXT    NOT NULL DEFAULT '[]',
    translation    TEXT    NOT NULL DEFAULT '',
    translation_lang TEXT  NOT NULL DEFAULT '',
    translation_shown INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id, msg_id),
    FOREIGN KEY (peer_kind, peer_id) REFERENCES peers(peer_kind, peer_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS messages_order ON messages(peer_kind, peer_id, date, msg_id);

CREATE TABLE IF NOT EXISTS message_entities (
    peer_kind   INTEGER NOT NULL,
    peer_id     INTEGER NOT NULL,
    msg_id      INTEGER NOT NULL,
    entity_index INTEGER NOT NULL,
    entity_kind INTEGER NOT NULL,
    offset      INTEGER NOT NULL DEFAULT 0,
    length      INTEGER NOT NULL DEFAULT 0,
    url         TEXT    NOT NULL DEFAULT '',
    user_id     INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id, msg_id, entity_index),
    FOREIGN KEY (peer_kind, peer_id, msg_id) REFERENCES messages(peer_kind, peer_id, msg_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS message_media (
    peer_kind          INTEGER NOT NULL,
    peer_id            INTEGER NOT NULL,
    msg_id             INTEGER NOT NULL,
    media_kind         INTEGER NOT NULL,
    photo_id           INTEGER NOT NULL DEFAULT 0,
    document_id        INTEGER NOT NULL DEFAULT 0,
    location_thumb_size TEXT   NOT NULL DEFAULT '',
    thumb_size         TEXT    NOT NULL DEFAULT '',
    thumb_width        INTEGER NOT NULL DEFAULT 0,
    thumb_height       INTEGER NOT NULL DEFAULT 0,
    width              INTEGER NOT NULL DEFAULT 0,
    height             INTEGER NOT NULL DEFAULT 0,
    duration           INTEGER NOT NULL DEFAULT 0,
    waveform           BLOB,
    file_name          TEXT    NOT NULL DEFAULT '',
    mime_type          TEXT    NOT NULL DEFAULT '',
    size               INTEGER NOT NULL DEFAULT 0,
    title              TEXT    NOT NULL DEFAULT '',
    description        TEXT    NOT NULL DEFAULT '',
    site_name          TEXT    NOT NULL DEFAULT '',
    url                TEXT    NOT NULL DEFAULT '',
    webpage_type       TEXT    NOT NULL DEFAULT '',
    author             TEXT    NOT NULL DEFAULT '',
    dice_value         INTEGER NOT NULL DEFAULT 0,
    dice_emoticon      TEXT    NOT NULL DEFAULT '',
    game_id            INTEGER NOT NULL DEFAULT 0,
    game_access_hash   INTEGER NOT NULL DEFAULT 0,
    game_short_name    TEXT    NOT NULL DEFAULT '',
    invoice_currency   TEXT    NOT NULL DEFAULT '',
    invoice_total      INTEGER NOT NULL DEFAULT 0,
    invoice_receipt_id INTEGER NOT NULL DEFAULT 0,
    invoice_test       INTEGER NOT NULL DEFAULT 0,
    invoice_shipping   INTEGER NOT NULL DEFAULT 0,
    giveaway_quantity  INTEGER NOT NULL DEFAULT 0,
    giveaway_months    INTEGER NOT NULL DEFAULT 0,
    giveaway_stars     INTEGER NOT NULL DEFAULT 0,
    giveaway_until     INTEGER NOT NULL DEFAULT 0,
    giveaway_winners   INTEGER NOT NULL DEFAULT 0,
    giveaway_unclaimed INTEGER NOT NULL DEFAULT 0,
    giveaway_refunded  INTEGER NOT NULL DEFAULT 0,
    giveaway_only_new  INTEGER NOT NULL DEFAULT 0,
    story_peer         TEXT    NOT NULL DEFAULT '',
    story_id           INTEGER NOT NULL DEFAULT 0,
    story_mention      INTEGER NOT NULL DEFAULT 0,
    spoiler            INTEGER NOT NULL DEFAULT 0,
    paid_stars         INTEGER NOT NULL DEFAULT 0,
    paid_count         INTEGER NOT NULL DEFAULT 0,
    paid_unlocked      INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (peer_kind, peer_id, msg_id),
    FOREIGN KEY (peer_kind, peer_id, msg_id) REFERENCES messages(peer_kind, peer_id, msg_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sticker_sets (
    set_id      INTEGER PRIMARY KEY,
    access_hash INTEGER NOT NULL DEFAULT 0,
    title       TEXT    NOT NULL DEFAULT '',
    short_name  TEXT    NOT NULL DEFAULT '',
    count       INTEGER NOT NULL DEFAULT 0,
    position    INTEGER NOT NULL DEFAULT 0,
    updated_at  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS sticker_docs (
    set_id         INTEGER NOT NULL,
    document_id    INTEGER NOT NULL,
    access_hash    INTEGER NOT NULL DEFAULT 0,
    file_reference BLOB,
    dc_id          INTEGER NOT NULL DEFAULT 0,
    mime_type      TEXT    NOT NULL DEFAULT '',
    width          INTEGER NOT NULL DEFAULT 0,
    height         INTEGER NOT NULL DEFAULT 0,
    emoji          TEXT    NOT NULL DEFAULT '',
    thumb_size     TEXT    NOT NULL DEFAULT '',
    position       INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (set_id, document_id),
    FOREIGN KEY (set_id) REFERENCES sticker_sets(set_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS sticker_docs_order ON sticker_docs(set_id, position);

CREATE TABLE IF NOT EXISTS custom_emoji_docs (
    document_id    INTEGER PRIMARY KEY,
    access_hash    INTEGER NOT NULL DEFAULT 0,
    file_reference BLOB,
    dc_id          INTEGER NOT NULL DEFAULT 0,
    mime_type      TEXT    NOT NULL DEFAULT '',
    width          INTEGER NOT NULL DEFAULT 0,
    height         INTEGER NOT NULL DEFAULT 0,
    emoji          TEXT    NOT NULL DEFAULT '',
    thumb_size     TEXT    NOT NULL DEFAULT '',
    updated_at     INTEGER NOT NULL DEFAULT 0
);
