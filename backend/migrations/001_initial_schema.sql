CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS profiles (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    mode TEXT NOT NULL,
    preference_tags TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS profile_credentials (
    profile_id TEXT PRIMARY KEY,
    pin TEXT NOT NULL,
    face_descriptor TEXT NOT NULL DEFAULT '',
    face_image_path TEXT NOT NULL DEFAULT '',
    face_captured_at TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS apps (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    launch_url TEXT NOT NULL DEFAULT '',
    icon TEXT NOT NULL,
    category TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    room TEXT NOT NULL,
    device_type TEXT NOT NULL,
    status TEXT NOT NULL,
    online INTEGER NOT NULL DEFAULT 1,
    provider TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_app_layouts (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    app_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    pinned INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (profile_id) REFERENCES profiles(id),
    FOREIGN KEY (app_id) REFERENCES apps(id)
);

CREATE TABLE IF NOT EXISTS app_launches (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    app_id TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id),
    FOREIGN KEY (app_id) REFERENCES apps(id)
);

CREATE TABLE IF NOT EXISTS home_cards (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    card_type TEXT NOT NULL,
    title TEXT NOT NULL,
    reason TEXT NOT NULL,
    severity TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id)
);

CREATE TABLE IF NOT EXISTS routines (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    trigger_type TEXT NOT NULL,
    requires_confirmation INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS routine_actions (
    id TEXT PRIMARY KEY,
    routine_id TEXT NOT NULL,
    device_id TEXT NOT NULL,
    command TEXT NOT NULL,
    value TEXT NOT NULL,
    FOREIGN KEY (routine_id) REFERENCES routines(id),
    FOREIGN KEY (device_id) REFERENCES devices(id)
);

CREATE TABLE IF NOT EXISTS routine_runs (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    routine_id TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id),
    FOREIGN KEY (routine_id) REFERENCES routines(id)
);

CREATE TABLE IF NOT EXISTS device_events (
    id TEXT PRIMARY KEY,
    device_id TEXT NOT NULL,
    severity TEXT NOT NULL,
    message TEXT NOT NULL,
    read INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    FOREIGN KEY (device_id) REFERENCES devices(id)
);

CREATE TABLE IF NOT EXISTS senior_checkins (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    status TEXT NOT NULL,
    reason TEXT NOT NULL,
    due_at TEXT NOT NULL,
    responded_at TEXT,
    FOREIGN KEY (profile_id) REFERENCES profiles(id)
);

CREATE TABLE IF NOT EXISTS emergency_events (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    phrase TEXT NOT NULL,
    status TEXT NOT NULL,
    countdown_sec INTEGER NOT NULL,
    notify_target TEXT NOT NULL,
    created_at TEXT NOT NULL,
    cancelled_at TEXT,
    FOREIGN KEY (profile_id) REFERENCES profiles(id)
);

CREATE TABLE IF NOT EXISTS guardian_notifications (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    emergency_event_id TEXT,
    status TEXT NOT NULL,
    target TEXT NOT NULL,
    message TEXT NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id),
    FOREIGN KEY (emergency_event_id) REFERENCES emergency_events(id)
);

CREATE TABLE IF NOT EXISTS media_contents (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    category TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS recommendations (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    media_content_id TEXT,
    title TEXT NOT NULL,
    category TEXT NOT NULL,
    reason TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id),
    FOREIGN KEY (media_content_id) REFERENCES media_contents(id)
);

CREATE TABLE IF NOT EXISTS ads (
    id TEXT PRIMARY KEY,
    slot TEXT NOT NULL,
    title TEXT NOT NULL,
    brand TEXT NOT NULL,
    mock_only INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS ad_impressions (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL,
    ad_id TEXT NOT NULL,
    shown_at TEXT NOT NULL,
    FOREIGN KEY (profile_id) REFERENCES profiles(id),
    FOREIGN KEY (ad_id) REFERENCES ads(id)
);
