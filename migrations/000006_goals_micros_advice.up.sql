ALTER TABLE users
    ADD COLUMN IF NOT EXISTS goal TEXT NOT NULL DEFAULT 'maintain',
    ADD COLUMN IF NOT EXISTS goal_weight_kg DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS body_fat_pct DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS training_days_per_week INTEGER,
    ADD COLUMN IF NOT EXISTS reminders_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS micro_targets JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_goal_check;
ALTER TABLE users
    ADD CONSTRAINT users_goal_check
    CHECK (goal IN ('cut', 'lean_bulk', 'maintain', 'aggressive_bulk'));

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_goal_weight_kg_check;
ALTER TABLE users
    ADD CONSTRAINT users_goal_weight_kg_check
    CHECK (goal_weight_kg IS NULL OR (goal_weight_kg > 0 AND goal_weight_kg < 500));

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_body_fat_pct_check;
ALTER TABLE users
    ADD CONSTRAINT users_body_fat_pct_check
    CHECK (body_fat_pct IS NULL OR (body_fat_pct > 0 AND body_fat_pct < 70));

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_training_days_per_week_check;
ALTER TABLE users
    ADD CONSTRAINT users_training_days_per_week_check
    CHECK (training_days_per_week IS NULL OR (training_days_per_week >= 0 AND training_days_per_week <= 7));

ALTER TABLE meals
    ADD COLUMN IF NOT EXISTS micronutrients JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE meal_items
    ADD COLUMN IF NOT EXISTS micronutrients JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE TABLE IF NOT EXISTS daily_advice (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day DATE NOT NULL,
    body TEXT NOT NULL,
    lang TEXT NOT NULL DEFAULT 'uk',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, day)
);

CREATE TABLE IF NOT EXISTS pending_clarifications (
    telegram_id BIGINT PRIMARY KEY,
    raw_text TEXT NOT NULL,
    question TEXT NOT NULL,
    options JSONB NOT NULL DEFAULT '[]'::jsonb,
    ask_count INTEGER NOT NULL DEFAULT 1,
    awaiting_other BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS job_runs (
    job TEXT NOT NULL,
    day DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (job, day)
);
