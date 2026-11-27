DROP TABLE IF EXISTS job_runs;
DROP TABLE IF EXISTS pending_clarifications;
DROP TABLE IF EXISTS daily_advice;

ALTER TABLE meal_items
    DROP COLUMN IF EXISTS micronutrients;

ALTER TABLE meals
    DROP COLUMN IF EXISTS micronutrients;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_goal_check;
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_goal_weight_kg_check;
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_body_fat_pct_check;
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_training_days_per_week_check;

ALTER TABLE users
    DROP COLUMN IF EXISTS goal,
    DROP COLUMN IF EXISTS goal_weight_kg,
    DROP COLUMN IF EXISTS body_fat_pct,
    DROP COLUMN IF EXISTS training_days_per_week,
    DROP COLUMN IF EXISTS reminders_enabled,
    DROP COLUMN IF EXISTS micro_targets;
