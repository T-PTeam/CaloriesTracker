package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/root1/calories-tracker/internal/domain"
)

func (s *Store) UpsertBodyMeasurement(ctx context.Context, m domain.BodyMeasurement) (domain.BodyMeasurement, error) {
	const q = `
INSERT INTO body_measurements (
    user_id, recorded_at, weight_kg, body_fat_pct, muscle_mass_kg, water_pct, bmi, source, external_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (user_id, source, external_id) DO UPDATE SET
    recorded_at = EXCLUDED.recorded_at,
    weight_kg = COALESCE(EXCLUDED.weight_kg, body_measurements.weight_kg),
    body_fat_pct = COALESCE(EXCLUDED.body_fat_pct, body_measurements.body_fat_pct),
    muscle_mass_kg = COALESCE(EXCLUDED.muscle_mass_kg, body_measurements.muscle_mass_kg),
    water_pct = COALESCE(EXCLUDED.water_pct, body_measurements.water_pct),
    bmi = COALESCE(EXCLUDED.bmi, body_measurements.bmi)
RETURNING id, user_id, recorded_at, weight_kg, body_fat_pct, muscle_mass_kg, water_pct, bmi, source, external_id, created_at`
	out, err := scanBodyMeasurement(s.pool.QueryRow(
		ctx,
		q,
		m.UserID,
		m.RecordedAt.UTC(),
		m.WeightKg,
		m.BodyFatPct,
		m.MuscleMassKg,
		m.WaterPct,
		m.BMI,
		m.Source,
		m.ExternalID,
	))
	if err != nil {
		return domain.BodyMeasurement{}, fmt.Errorf("upsert body measurement: %w", err)
	}
	return out, nil
}

func (s *Store) ListBodyMeasurements(ctx context.Context, userID int64, from, to time.Time) ([]domain.BodyMeasurement, error) {
	const q = `
SELECT id, user_id, recorded_at, weight_kg, body_fat_pct, muscle_mass_kg, water_pct, bmi, source, external_id, created_at
FROM body_measurements
WHERE user_id = $1
  AND recorded_at >= $2
  AND recorded_at < $3
ORDER BY recorded_at ASC`
	rows, err := s.pool.Query(ctx, q, userID, from.UTC(), to.UTC())
	if err != nil {
		return nil, fmt.Errorf("list body measurements: %w", err)
	}
	defer rows.Close()

	out := make([]domain.BodyMeasurement, 0)
	for rows.Next() {
		m, err := scanBodyMeasurement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) DeleteBodyMeasurement(ctx context.Context, userID, id int64) error {
	const q = `DELETE FROM body_measurements WHERE id = $1 AND user_id = $2`
	tag, err := s.pool.Exec(ctx, q, id, userID)
	if err != nil {
		return fmt.Errorf("delete body measurement: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("body measurement not found")
	}
	return nil
}

func (s *Store) LatestBodyMeasurement(ctx context.Context, userID int64) (domain.BodyMeasurement, error) {
	const q = `
SELECT id, user_id, recorded_at, weight_kg, body_fat_pct, muscle_mass_kg, water_pct, bmi, source, external_id, created_at
FROM body_measurements
WHERE user_id = $1
ORDER BY recorded_at DESC
LIMIT 1`
	m, err := scanBodyMeasurement(s.pool.QueryRow(ctx, q, userID))
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.BodyMeasurement{}, pgx.ErrNoRows
		}
		return domain.BodyMeasurement{}, fmt.Errorf("latest body measurement: %w", err)
	}
	return m, nil
}

func (s *Store) ApplyLatestBodyMetrics(ctx context.Context, userID int64, weightKg, bodyFatPct *float64) error {
	const q = `
UPDATE users
SET weight_kg = COALESCE($2, weight_kg),
    body_fat_pct = COALESCE($3, body_fat_pct)
WHERE id = $1`
	_, err := s.pool.Exec(ctx, q, userID, weightKg, bodyFatPct)
	if err != nil {
		return fmt.Errorf("apply latest body metrics: %w", err)
	}
	return nil
}

func (s *Store) UpsertHealthConnection(ctx context.Context, conn domain.HealthConnection) (domain.HealthConnection, error) {
	const q = `
INSERT INTO health_connections (
    user_id, provider, access_token, refresh_token, token_expiry, webhook_token, scopes, connected_at, last_sync_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8, NOW()), $9)
ON CONFLICT (user_id, provider) DO UPDATE SET
    access_token = EXCLUDED.access_token,
    refresh_token = COALESCE(EXCLUDED.refresh_token, health_connections.refresh_token),
    token_expiry = EXCLUDED.token_expiry,
    webhook_token = COALESCE(EXCLUDED.webhook_token, health_connections.webhook_token),
    scopes = EXCLUDED.scopes,
    connected_at = COALESCE(health_connections.connected_at, EXCLUDED.connected_at, NOW()),
    last_sync_at = COALESCE(EXCLUDED.last_sync_at, health_connections.last_sync_at)
RETURNING user_id, provider, COALESCE(access_token, ''), COALESCE(refresh_token, ''), token_expiry,
          COALESCE(webhook_token, ''), COALESCE(scopes, ''), connected_at, last_sync_at`
	out, err := scanHealthConnection(s.pool.QueryRow(
		ctx,
		q,
		conn.UserID,
		conn.Provider,
		nullIfEmpty(conn.AccessToken),
		nullIfEmpty(conn.RefreshToken),
		conn.TokenExpiry,
		nullIfEmpty(conn.WebhookToken),
		conn.Scopes,
		conn.ConnectedAt,
		conn.LastSyncAt,
	))
	if err != nil {
		return domain.HealthConnection{}, fmt.Errorf("upsert health connection: %w", err)
	}
	return out, nil
}

func (s *Store) GetHealthConnection(ctx context.Context, userID int64, provider string) (domain.HealthConnection, error) {
	const q = `
SELECT user_id, provider, COALESCE(access_token, ''), COALESCE(refresh_token, ''), token_expiry,
       COALESCE(webhook_token, ''), COALESCE(scopes, ''), connected_at, last_sync_at
FROM health_connections
WHERE user_id = $1 AND provider = $2`
	out, err := scanHealthConnection(s.pool.QueryRow(ctx, q, userID, provider))
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.HealthConnection{}, pgx.ErrNoRows
		}
		return domain.HealthConnection{}, fmt.Errorf("get health connection: %w", err)
	}
	return out, nil
}

func (s *Store) FindHealthConnectionByWebhookToken(ctx context.Context, token string) (domain.HealthConnection, error) {
	const q = `
SELECT user_id, provider, COALESCE(access_token, ''), COALESCE(refresh_token, ''), token_expiry,
       COALESCE(webhook_token, ''), COALESCE(scopes, ''), connected_at, last_sync_at
FROM health_connections
WHERE webhook_token = $1 AND provider = $2`
	out, err := scanHealthConnection(s.pool.QueryRow(ctx, q, token, domain.HealthProviderAppleHealth))
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.HealthConnection{}, pgx.ErrNoRows
		}
		return domain.HealthConnection{}, fmt.Errorf("find health connection by webhook: %w", err)
	}
	return out, nil
}

func (s *Store) ListHealthConnections(ctx context.Context, userID int64) ([]domain.HealthConnection, error) {
	const q = `
SELECT user_id, provider, COALESCE(access_token, ''), COALESCE(refresh_token, ''), token_expiry,
       COALESCE(webhook_token, ''), COALESCE(scopes, ''), connected_at, last_sync_at
FROM health_connections
WHERE user_id = $1`
	rows, err := s.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, fmt.Errorf("list health connections: %w", err)
	}
	defer rows.Close()
	out := make([]domain.HealthConnection, 0)
	for rows.Next() {
		c, err := scanHealthConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) DeleteHealthConnection(ctx context.Context, userID int64, provider string) error {
	const q = `DELETE FROM health_connections WHERE user_id = $1 AND provider = $2`
	_, err := s.pool.Exec(ctx, q, userID, provider)
	if err != nil {
		return fmt.Errorf("delete health connection: %w", err)
	}
	return nil
}

func (s *Store) MarkHealthSynced(ctx context.Context, userID int64, provider string, at time.Time) error {
	const q = `UPDATE health_connections SET last_sync_at = $3 WHERE user_id = $1 AND provider = $2`
	_, err := s.pool.Exec(ctx, q, userID, provider, at.UTC())
	if err != nil {
		return fmt.Errorf("mark health synced: %w", err)
	}
	return nil
}

func (s *Store) ListGoogleFitConnections(ctx context.Context) ([]domain.HealthConnection, error) {
	const q = `
SELECT user_id, provider, COALESCE(access_token, ''), COALESCE(refresh_token, ''), token_expiry,
       COALESCE(webhook_token, ''), COALESCE(scopes, ''), connected_at, last_sync_at
FROM health_connections
WHERE provider = $1 AND refresh_token IS NOT NULL AND refresh_token <> ''`
	rows, err := s.pool.Query(ctx, q, domain.HealthProviderGoogleFit)
	if err != nil {
		return nil, fmt.Errorf("list google fit connections: %w", err)
	}
	defer rows.Close()
	out := make([]domain.HealthConnection, 0)
	for rows.Next() {
		c, err := scanHealthConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func scanBodyMeasurement(row pgx.Row) (domain.BodyMeasurement, error) {
	var m domain.BodyMeasurement
	err := row.Scan(
		&m.ID,
		&m.UserID,
		&m.RecordedAt,
		&m.WeightKg,
		&m.BodyFatPct,
		&m.MuscleMassKg,
		&m.WaterPct,
		&m.BMI,
		&m.Source,
		&m.ExternalID,
		&m.CreatedAt,
	)
	return m, err
}

func scanHealthConnection(row pgx.Row) (domain.HealthConnection, error) {
	var c domain.HealthConnection
	err := row.Scan(
		&c.UserID,
		&c.Provider,
		&c.AccessToken,
		&c.RefreshToken,
		&c.TokenExpiry,
		&c.WebhookToken,
		&c.Scopes,
		&c.ConnectedAt,
		&c.LastSyncAt,
	)
	return c, err
}

func nullIfEmpty(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
