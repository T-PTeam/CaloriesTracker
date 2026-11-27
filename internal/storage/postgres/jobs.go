package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/parser"
)

func (s *Store) UpdateUserMicroTargets(ctx context.Context, userID int64, targets domain.MicroTargets) (domain.User, error) {
	const q = `
UPDATE users
SET micro_targets = $2
WHERE id = $1
RETURNING ` + userSelectColumns
	u, err := scanUser(s.pool.QueryRow(ctx, q, userID, string(domain.EncodeMicroTargets(targets))))
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.User{}, fmt.Errorf("user not found")
		}
		return domain.User{}, fmt.Errorf("update micro targets: %w", err)
	}
	return u, nil
}

func (s *Store) UpsertPendingClarification(ctx context.Context, pending domain.PendingClarification) error {
	options, err := json.Marshal(pending.Options)
	if err != nil {
		return fmt.Errorf("marshal clarification options: %w", err)
	}
	const q = `
INSERT INTO pending_clarifications (telegram_id, raw_text, question, options, ask_count, awaiting_other, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (telegram_id) DO UPDATE SET
  raw_text = EXCLUDED.raw_text,
  question = EXCLUDED.question,
  options = EXCLUDED.options,
  ask_count = EXCLUDED.ask_count,
  awaiting_other = EXCLUDED.awaiting_other,
  expires_at = EXCLUDED.expires_at`
	_, err = s.pool.Exec(
		ctx,
		q,
		pending.TelegramID,
		pending.RawText,
		pending.Question,
		string(options),
		pending.AskCount,
		pending.AwaitingOther,
		pending.ExpiresAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("upsert pending clarification: %w", err)
	}
	return nil
}

func (s *Store) GetPendingClarification(ctx context.Context, telegramID int64) (domain.PendingClarification, error) {
	const q = `
SELECT telegram_id, raw_text, question, options, ask_count, awaiting_other, expires_at
FROM pending_clarifications
WHERE telegram_id = $1`
	var pending domain.PendingClarification
	var options []byte
	err := s.pool.QueryRow(ctx, q, telegramID).Scan(
		&pending.TelegramID,
		&pending.RawText,
		&pending.Question,
		&options,
		&pending.AskCount,
		&pending.AwaitingOther,
		&pending.ExpiresAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.PendingClarification{}, fmt.Errorf("pending clarification not found")
		}
		return domain.PendingClarification{}, fmt.Errorf("get pending clarification: %w", err)
	}
	if len(options) > 0 {
		if err := json.Unmarshal(options, &pending.Options); err != nil {
			pending.Options = []string{}
		}
	}
	if pending.Options == nil {
		pending.Options = []string{}
	}
	return pending, nil
}

func (s *Store) DeletePendingClarification(ctx context.Context, telegramID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM pending_clarifications WHERE telegram_id = $1`, telegramID)
	if err != nil {
		return fmt.Errorf("delete pending clarification: %w", err)
	}
	return nil
}

func (s *Store) UpsertDailyAdvice(ctx context.Context, advice domain.DailyAdvice) error {
	const q = `
INSERT INTO daily_advice (user_id, day, body, lang, created_at)
VALUES ($1, $2, $3, $4, NOW())
ON CONFLICT (user_id, day) DO UPDATE SET
  body = EXCLUDED.body,
  lang = EXCLUDED.lang,
  created_at = NOW()`
	day := advice.Day.In(parser.MealLocation()).Format("2006-01-02")
	_, err := s.pool.Exec(ctx, q, advice.UserID, day, advice.Body, domain.NormalizeLanguage(advice.Lang))
	if err != nil {
		return fmt.Errorf("upsert daily advice: %w", err)
	}
	return nil
}

func (s *Store) LatestAdvice(ctx context.Context, userID int64) (domain.DailyAdvice, error) {
	const q = `
SELECT user_id, day, body, lang, created_at
FROM daily_advice
WHERE user_id = $1
ORDER BY day DESC
LIMIT 1`
	return scanAdvice(s.pool.QueryRow(ctx, q, userID))
}

func (s *Store) AdviceForDay(ctx context.Context, userID int64, day time.Time) (domain.DailyAdvice, error) {
	const q = `
SELECT user_id, day, body, lang, created_at
FROM daily_advice
WHERE user_id = $1 AND day = $2`
	key := day.In(parser.MealLocation()).Format("2006-01-02")
	return scanAdvice(s.pool.QueryRow(ctx, q, userID, key))
}

func scanAdvice(row pgx.Row) (domain.DailyAdvice, error) {
	var advice domain.DailyAdvice
	err := row.Scan(&advice.UserID, &advice.Day, &advice.Body, &advice.Lang, &advice.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.DailyAdvice{}, fmt.Errorf("advice not found")
		}
		return domain.DailyAdvice{}, fmt.Errorf("scan advice: %w", err)
	}
	return advice, nil
}

func (s *Store) ListReminderUsers(ctx context.Context) ([]domain.User, error) {
	const q = `SELECT ` + userSelectColumns + ` FROM users WHERE reminders_enabled = TRUE AND telegram_id <> 0`
	return s.scanUsers(ctx, q)
}

func (s *Store) ListAdviceUsers(ctx context.Context) ([]domain.User, error) {
	const q = `SELECT ` + userSelectColumns + ` FROM users WHERE telegram_id <> 0`
	return s.scanUsers(ctx, q)
}

func (s *Store) scanUsers(ctx context.Context, q string) ([]domain.User, error) {
	rows, err := s.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list users rows: %w", err)
	}
	return users, nil
}

func (s *Store) ClaimJobRun(ctx context.Context, job, day string) (bool, error) {
	const q = `
INSERT INTO job_runs (job, day)
VALUES ($1, $2)
ON CONFLICT (job, day) DO NOTHING`
	tag, err := s.pool.Exec(ctx, q, job, day)
	if err != nil {
		return false, fmt.Errorf("claim job run: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) DailyMicronutrients(ctx context.Context, userID int64, from, to time.Time) (map[string]domain.MicroAmounts, error) {
	const q = `
SELECT (created_at AT TIME ZONE 'Europe/Kyiv')::date AS day, COALESCE(micronutrients, '{}'::jsonb)
FROM meals
WHERE user_id = $1 AND created_at >= $2 AND created_at < $3`

	rows, err := s.pool.Query(ctx, q, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("daily micronutrients: %w", err)
	}
	defer rows.Close()

	out := make(map[string]domain.MicroAmounts)
	for rows.Next() {
		var day time.Time
		var raw []byte
		if err := rows.Scan(&day, &raw); err != nil {
			return nil, fmt.Errorf("scan daily micronutrients: %w", err)
		}
		key := day.Format("2006-01-02")
		out[key] = domain.SumMicroAmounts(out[key], domain.DecodeMicroAmounts(raw))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("daily micronutrients rows: %w", err)
	}
	return out, nil
}
