-- Accounts, sessions and progress. Times are Unix seconds.

CREATE TABLE users (
  id          INTEGER PRIMARY KEY,
  github_id   INTEGER NOT NULL UNIQUE,
  login       TEXT NOT NULL,
  name        TEXT,
  avatar_url  TEXT,
  email       TEXT,
  plan        TEXT NOT NULL DEFAULT 'free',
  created_at  INTEGER NOT NULL
);

-- A signed-in browser (kind 'web') or terminal (kind 'cli'). Only a hash of the
-- token is stored. id is a public handle for the settings page.
CREATE TABLE sessions (
  token_hash    TEXT PRIMARY KEY,
  id            TEXT NOT NULL UNIQUE,
  user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind          TEXT NOT NULL CHECK (kind IN ('web', 'cli')),
  device        TEXT,
  created_at    INTEGER NOT NULL,
  last_used_at  INTEGER NOT NULL,
  expires_at    INTEGER NOT NULL,
  -- Rate limit for run uploads: runs counted since window_start.
  window_start  INTEGER NOT NULL DEFAULT 0,
  window_count  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX sessions_user ON sessions(user_id);

-- `recreate login` codes. The CLI holds the device code; the learner types or
-- clicks the user code in the browser.
CREATE TABLE device_codes (
  device_hash  TEXT PRIMARY KEY,
  user_code    TEXT NOT NULL UNIQUE,
  device_name  TEXT,
  user_id      INTEGER REFERENCES users(id) ON DELETE CASCADE,
  denied       INTEGER NOT NULL DEFAULT 0,
  expires_at   INTEGER NOT NULL
);

-- One project folder made by `recreate init` (its recreate.toml id).
CREATE TABLE attempts (
  user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  project_id     TEXT NOT NULL,
  challenge      TEXT NOT NULL,
  language       TEXT NOT NULL,
  current_stage  INTEGER NOT NULL,
  started_at     INTEGER NOT NULL,
  updated_at     INTEGER NOT NULL,
  finished_at    INTEGER,
  PRIMARY KEY (user_id, project_id)
);

CREATE TABLE stage_completions (
  user_id       INTEGER NOT NULL,
  project_id    TEXT NOT NULL,
  slug          TEXT NOT NULL,
  completed_at  INTEGER NOT NULL,
  PRIMARY KEY (user_id, project_id, slug),
  FOREIGN KEY (user_id, project_id) REFERENCES attempts(user_id, project_id) ON DELETE CASCADE
);
