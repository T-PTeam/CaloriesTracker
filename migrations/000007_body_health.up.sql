CREATE TABLE IF NOT EXISTS body_measurements (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    recorded_at TIMESTAMPTZ NOT NULL,
    weight_kg DOUBLE PRECISION,
    body_fat_pct DOUBLE PRECISION,
    muscle_mass_kg DOUBLE PRECISION,
    water_pct DOUBLE PRECISION,
    bmi DOUBLE PRECISION,
    source TEXT NOT NULL,
    external_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT body_measurements_external_unique UNIQUE (user_id, source, external_id),
    CONSTRAINT body_measurements_source_check
        CHECK (source IN ('manual', 'google_fit', 'apple_health')),
    CONSTRAINT body_measurements_weight_check
        CHECK (weight_kg IS NULL OR (weight_kg > 0 AND weight_kg < 500)),
    CONSTRAINT body_measurements_body_fat_check
        CHECK (body_fat_pct IS NULL OR (body_fat_pct > 0 AND body_fat_pct < 70)),
    CONSTRAINT body_measurements_muscle_check
        CHECK (muscle_mass_kg IS NULL OR (muscle_mass_kg > 0 AND muscle_mass_kg < 500)),
    CONSTRAINT body_measurements_water_check
        CHECK (water_pct IS NULL OR (water_pct > 0 AND water_pct < 100)),
    CONSTRAINT body_measurements_bmi_check
        CHECK (bmi IS NULL OR (bmi > 0 AND bmi < 100)),
    CONSTRAINT body_measurements_has_value_check
        CHECK (
            weight_kg IS NOT NULL
            OR body_fat_pct IS NOT NULL
            OR muscle_mass_kg IS NOT NULL
            OR water_pct IS NOT NULL
            OR bmi IS NOT NULL
        )
);

CREATE INDEX IF NOT EXISTS body_measurements_user_recorded_idx
    ON body_measurements (user_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS health_connections (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    access_token TEXT,
    refresh_token TEXT,
    token_expiry TIMESTAMPTZ,
    webhook_token TEXT,
    scopes TEXT NOT NULL DEFAULT '',
    connected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_sync_at TIMESTAMPTZ,
    CONSTRAINT health_connections_provider_check
        CHECK (provider IN ('google_fit', 'apple_health')),
    PRIMARY KEY (user_id, provider)
);

CREATE UNIQUE INDEX IF NOT EXISTS health_connections_webhook_token_uidx
    ON health_connections (webhook_token)
    WHERE webhook_token IS NOT NULL;
