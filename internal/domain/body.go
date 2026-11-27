package domain

import "time"

const (
	BodySourceManual      = "manual"
	BodySourceGoogleFit   = "google_fit"
	BodySourceAppleHealth = "apple_health"

	HealthProviderGoogleFit   = "google_fit"
	HealthProviderAppleHealth = "apple_health"
)

type BodyMeasurement struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	RecordedAt    time.Time `json:"recorded_at"`
	WeightKg      *float64  `json:"weight_kg,omitempty"`
	BodyFatPct    *float64  `json:"body_fat_pct,omitempty"`
	MuscleMassKg  *float64  `json:"muscle_mass_kg,omitempty"`
	WaterPct      *float64  `json:"water_pct,omitempty"`
	BMI           *float64  `json:"bmi,omitempty"`
	Source        string    `json:"source"`
	ExternalID    string    `json:"external_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type HealthConnection struct {
	UserID       int64
	Provider     string
	AccessToken  string
	RefreshToken string
	TokenExpiry  *time.Time
	WebhookToken string
	Scopes       string
	ConnectedAt  time.Time
	LastSyncAt   *time.Time
}

type HealthConnectionStatus struct {
	Provider    string     `json:"provider"`
	Connected   bool       `json:"connected"`
	ConnectedAt *time.Time `json:"connected_at,omitempty"`
	LastSyncAt  *time.Time `json:"last_sync_at,omitempty"`
	WebhookURL  string     `json:"webhook_url,omitempty"`
	Configured  bool       `json:"configured"`
}
