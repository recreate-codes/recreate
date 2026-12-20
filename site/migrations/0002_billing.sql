-- Pro: Stripe customers, subscriptions, Lifetime purchases, hand-given Pro,
-- and `recreate submit` uploads. Times are Unix seconds.
--
-- users.plan ('free' or 'pro') is a cache that the Worker recomputes from the
-- tables below after every Stripe event, so Pro checks are one column read.

ALTER TABLE users ADD COLUMN stripe_customer_id TEXT;
CREATE UNIQUE INDEX users_stripe_customer ON users(stripe_customer_id);

-- Monthly and Yearly. One row per Stripe subscription, as Stripe last reported it.
CREATE TABLE subscriptions (
  id                    TEXT PRIMARY KEY,          -- sub_...
  user_id               INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  price_id              TEXT NOT NULL,
  interval              TEXT,                      -- 'month' or 'year'
  status                TEXT NOT NULL,             -- Stripe's: active, trialing, past_due, canceled, unpaid, ...
  current_period_end    INTEGER,
  cancel_at_period_end  INTEGER NOT NULL DEFAULT 0,
  cancel_at             INTEGER,
  updated_at            INTEGER NOT NULL
);
CREATE INDEX subscriptions_user ON subscriptions(user_id);

-- Lifetime. One row per paid Checkout Session.
CREATE TABLE purchases (
  id                 TEXT PRIMARY KEY,             -- cs_... (the Checkout Session)
  user_id            INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  payment_intent_id  TEXT UNIQUE,
  price_id           TEXT,
  amount             INTEGER NOT NULL,             -- smallest currency unit
  currency           TEXT NOT NULL,
  status             TEXT NOT NULL CHECK (status IN ('paid', 'refunded', 'disputed')),
  created_at         INTEGER NOT NULL
);
CREATE INDEX purchases_user ON purchases(user_id);

-- Pro given by hand, without Stripe (friends, testers, apologies).
-- until NULL means forever.
CREATE TABLE pro_grants (
  id          INTEGER PRIMARY KEY,
  user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  reason      TEXT NOT NULL,
  until       INTEGER,
  created_at  INTEGER NOT NULL
);
CREATE INDEX pro_grants_user ON pro_grants(user_id);

-- Stripe webhook events already handled, so a retried delivery is a no-op.
CREATE TABLE stripe_events (
  id           TEXT PRIMARY KEY,                   -- evt_...
  type         TEXT NOT NULL,
  received_at  INTEGER NOT NULL
);

-- `recreate submit`. The files themselves are in R2 at r2_key.
CREATE TABLE submissions (
  id          TEXT PRIMARY KEY,
  user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  project_id  TEXT NOT NULL,
  challenge   TEXT NOT NULL,
  language    TEXT NOT NULL,
  stage       INTEGER NOT NULL,                    -- highest stage passed when submitted
  stage_slug  TEXT NOT NULL,
  commit_sha  TEXT,
  dirty       INTEGER NOT NULL DEFAULT 0,          -- had uncommitted changes
  r2_key      TEXT NOT NULL,
  bytes       INTEGER NOT NULL,
  files       INTEGER NOT NULL,
  created_at  INTEGER NOT NULL
);
CREATE INDEX submissions_user ON submissions(user_id, challenge, created_at);
