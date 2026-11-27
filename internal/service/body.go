package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/healthfit"
)

var (
	ErrHealthNotConfigured = errors.New("google fit oauth is not configured")
	ErrHealthNotConnected  = errors.New("health provider is not connected")
	ErrInvalidBodyInput    = errors.New("invalid body measurement")
	ErrInvalidOAuthState   = errors.New("invalid oauth state")
)

type BodyStore interface {
	UpsertBodyMeasurement(ctx context.Context, m domain.BodyMeasurement) (domain.BodyMeasurement, error)
	ListBodyMeasurements(ctx context.Context, userID int64, from, to time.Time) ([]domain.BodyMeasurement, error)
	DeleteBodyMeasurement(ctx context.Context, userID, id int64) error
	LatestBodyMeasurement(ctx context.Context, userID int64) (domain.BodyMeasurement, error)
	ApplyLatestBodyMetrics(ctx context.Context, userID int64, weightKg, bodyFatPct *float64) error
	UpsertHealthConnection(ctx context.Context, conn domain.HealthConnection) (domain.HealthConnection, error)
	GetHealthConnection(ctx context.Context, userID int64, provider string) (domain.HealthConnection, error)
	FindHealthConnectionByWebhookToken(ctx context.Context, token string) (domain.HealthConnection, error)
	ListHealthConnections(ctx context.Context, userID int64) ([]domain.HealthConnection, error)
	DeleteHealthConnection(ctx context.Context, userID int64, provider string) error
	MarkHealthSynced(ctx context.Context, userID int64, provider string, at time.Time) error
	ListGoogleFitConnections(ctx context.Context) ([]domain.HealthConnection, error)
}

type BodyService struct {
	store     BodyStore
	google    *healthfit.GoogleClient
	jwtSecret []byte
	webAppURL string
	apiBase   string
}

func NewBodyService(store BodyStore, google *healthfit.GoogleClient, jwtSecret, webAppURL, apiBase string) *BodyService {
	return &BodyService{
		store:     store,
		google:    google,
		jwtSecret: []byte(jwtSecret),
		webAppURL: webAppURL,
		apiBase:   strings.TrimRight(apiBase, "/"),
	}
}

type BodyStatusResponse struct {
	Google healthfitStatus `json:"google_fit"`
	Apple  healthfitStatus `json:"apple_health"`
}

type healthfitStatus struct {
	Configured  bool       `json:"configured"`
	Connected   bool       `json:"connected"`
	ConnectedAt *time.Time `json:"connected_at,omitempty"`
	LastSyncAt  *time.Time `json:"last_sync_at,omitempty"`
	WebhookURL  string     `json:"webhook_url,omitempty"`
	WebhookToken string    `json:"webhook_token,omitempty"`
}

func (s *BodyService) Status(ctx context.Context, userID int64) (BodyStatusResponse, error) {
	conns, err := s.store.ListHealthConnections(ctx, userID)
	if err != nil {
		return BodyStatusResponse{}, err
	}
	byProvider := map[string]domain.HealthConnection{}
	for _, c := range conns {
		byProvider[c.Provider] = c
	}

	out := BodyStatusResponse{
		Google: healthfitStatus{Configured: s.google != nil && s.google.Enabled()},
		Apple:  healthfitStatus{Configured: true},
	}
	if c, ok := byProvider[domain.HealthProviderGoogleFit]; ok && c.RefreshToken != "" {
		out.Google.Connected = true
		out.Google.ConnectedAt = &c.ConnectedAt
		out.Google.LastSyncAt = c.LastSyncAt
	}
	if c, ok := byProvider[domain.HealthProviderAppleHealth]; ok && c.WebhookToken != "" {
		out.Apple.Connected = true
		out.Apple.ConnectedAt = &c.ConnectedAt
		out.Apple.LastSyncAt = c.LastSyncAt
		out.Apple.WebhookToken = c.WebhookToken
		out.Apple.WebhookURL = s.appleWebhookURL()
	}
	return out, nil
}

func (s *BodyService) List(ctx context.Context, userID int64, from, to time.Time) ([]domain.BodyMeasurement, error) {
	return s.store.ListBodyMeasurements(ctx, userID, from, to)
}

func (s *BodyService) CreateManual(ctx context.Context, userID int64, m domain.BodyMeasurement) (domain.BodyMeasurement, error) {
	if err := validateMeasurement(m); err != nil {
		return domain.BodyMeasurement{}, err
	}
	if m.RecordedAt.IsZero() {
		m.RecordedAt = time.Now().UTC()
	}
	m.UserID = userID
	m.Source = domain.BodySourceManual
	if m.ExternalID == "" {
		m.ExternalID = "manual-" + randomToken(12)
	}
	saved, err := s.store.UpsertBodyMeasurement(ctx, m)
	if err != nil {
		return domain.BodyMeasurement{}, err
	}
	_ = s.refreshProfileFromLatest(ctx, userID)
	return saved, nil
}

func (s *BodyService) Delete(ctx context.Context, userID, id int64) error {
	if err := s.store.DeleteBodyMeasurement(ctx, userID, id); err != nil {
		return err
	}
	_ = s.refreshProfileFromLatest(ctx, userID)
	return nil
}

func (s *BodyService) GoogleConnectURL(userID int64) (string, error) {
	if s.google == nil || !s.google.Enabled() {
		return "", ErrHealthNotConfigured
	}
	state, err := s.signOAuthState(userID)
	if err != nil {
		return "", err
	}
	return s.google.AuthCodeURL(state), nil
}

func (s *BodyService) HandleGoogleCallback(ctx context.Context, code, state string) (int64, error) {
	if s.google == nil || !s.google.Enabled() {
		return 0, ErrHealthNotConfigured
	}
	userID, err := s.parseOAuthState(state)
	if err != nil {
		return 0, ErrInvalidOAuthState
	}
	tok, err := s.google.Exchange(ctx, code)
	if err != nil {
		return 0, fmt.Errorf("google oauth exchange: %w", err)
	}
	_, err = s.store.UpsertHealthConnection(ctx, domain.HealthConnection{
		UserID:       userID,
		Provider:     domain.HealthProviderGoogleFit,
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		TokenExpiry:  healthfit.TokenExpiry(tok),
		Scopes:       "https://www.googleapis.com/auth/fitness.body.read",
		ConnectedAt:  time.Now().UTC(),
	})
	if err != nil {
		return 0, err
	}
	_, _ = s.SyncGoogle(ctx, userID, 90)
	return userID, nil
}

func (s *BodyService) SyncGoogle(ctx context.Context, userID int64, lookbackDays int) (int, error) {
	if s.google == nil || !s.google.Enabled() {
		return 0, ErrHealthNotConfigured
	}
	if lookbackDays <= 0 {
		lookbackDays = 90
	}
	conn, err := s.store.GetHealthConnection(ctx, userID, domain.HealthProviderGoogleFit)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrHealthNotConnected
		}
		return 0, err
	}
	tok, err := s.ensureGoogleAccess(ctx, conn)
	if err != nil {
		return 0, err
	}

	to := time.Now().UTC()
	from := to.AddDate(0, 0, -lookbackDays)
	samples, err := s.google.FetchBodySamples(ctx, tok.AccessToken, from, to)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, sample := range samples {
		if _, err := s.store.UpsertBodyMeasurement(ctx, healthfit.ToBodyMeasurement(userID, sample)); err != nil {
			return count, err
		}
		count++
	}
	now := time.Now().UTC()
	_ = s.store.MarkHealthSynced(ctx, userID, domain.HealthProviderGoogleFit, now)
	_ = s.refreshProfileFromLatest(ctx, userID)
	return count, nil
}

func (s *BodyService) DisconnectGoogle(ctx context.Context, userID int64) error {
	return s.store.DeleteHealthConnection(ctx, userID, domain.HealthProviderGoogleFit)
}

func (s *BodyService) EnableApple(ctx context.Context, userID int64) (BodyStatusResponse, error) {
	token := randomToken(24)
	_, err := s.store.UpsertHealthConnection(ctx, domain.HealthConnection{
		UserID:       userID,
		Provider:     domain.HealthProviderAppleHealth,
		WebhookToken: token,
		ConnectedAt:  time.Now().UTC(),
	})
	if err != nil {
		return BodyStatusResponse{}, err
	}
	return s.Status(ctx, userID)
}

func (s *BodyService) DisconnectApple(ctx context.Context, userID int64) error {
	return s.store.DeleteHealthConnection(ctx, userID, domain.HealthProviderAppleHealth)
}

func (s *BodyService) IngestApple(ctx context.Context, webhookToken string, m domain.BodyMeasurement) (domain.BodyMeasurement, error) {
	conn, err := s.store.FindHealthConnectionByWebhookToken(ctx, webhookToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.BodyMeasurement{}, ErrHealthNotConnected
		}
		return domain.BodyMeasurement{}, err
	}
	if err := validateMeasurement(m); err != nil {
		return domain.BodyMeasurement{}, err
	}
	if m.RecordedAt.IsZero() {
		m.RecordedAt = time.Now().UTC()
	}
	m.UserID = conn.UserID
	m.Source = domain.BodySourceAppleHealth
	if m.ExternalID == "" {
		m.ExternalID = fmt.Sprintf("ah-%d", m.RecordedAt.UTC().UnixNano())
	}
	saved, err := s.store.UpsertBodyMeasurement(ctx, m)
	if err != nil {
		return domain.BodyMeasurement{}, err
	}
	now := time.Now().UTC()
	_ = s.store.MarkHealthSynced(ctx, conn.UserID, domain.HealthProviderAppleHealth, now)
	_ = s.refreshProfileFromLatest(ctx, conn.UserID)
	return saved, nil
}

func (s *BodyService) SyncAllGoogle(ctx context.Context) {
	if s.google == nil || !s.google.Enabled() {
		return
	}
	conns, err := s.store.ListGoogleFitConnections(ctx)
	if err != nil {
		return
	}
	for _, conn := range conns {
		_, _ = s.SyncGoogle(ctx, conn.UserID, 14)
	}
}

func (s *BodyService) WebAppRedirect(status string) string {
	return healthfit.WebAppRedirect(s.webAppURL, status)
}

func (s *BodyService) ensureGoogleAccess(ctx context.Context, conn domain.HealthConnection) (*oauth2.Token, error) {
	if conn.AccessToken != "" && conn.TokenExpiry != nil && conn.TokenExpiry.After(time.Now().Add(2*time.Minute)) {
		return &oauth2.Token{
			AccessToken:  conn.AccessToken,
			RefreshToken: conn.RefreshToken,
			Expiry:       *conn.TokenExpiry,
		}, nil
	}
	if conn.RefreshToken == "" {
		return nil, ErrHealthNotConnected
	}
	tok, err := s.google.Refresh(ctx, conn.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("google token refresh: %w", err)
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = conn.RefreshToken
	}
	_, err = s.store.UpsertHealthConnection(ctx, domain.HealthConnection{
		UserID:       conn.UserID,
		Provider:     domain.HealthProviderGoogleFit,
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		TokenExpiry:  healthfit.TokenExpiry(tok),
		Scopes:       conn.Scopes,
		ConnectedAt:  conn.ConnectedAt,
		LastSyncAt:   conn.LastSyncAt,
	})
	if err != nil {
		return nil, err
	}
	return tok, nil
}

func (s *BodyService) refreshProfileFromLatest(ctx context.Context, userID int64) error {
	latest, err := s.store.LatestBodyMeasurement(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	return s.store.ApplyLatestBodyMetrics(ctx, userID, latest.WeightKg, latest.BodyFatPct)
}

func (s *BodyService) appleWebhookURL() string {
	base := s.apiBase
	if base == "" {
		base = s.webAppURL
	}
	return strings.TrimRight(base, "/") + "/api/health/apple/ingest"
}

type oauthStateClaims struct {
	UserID int64 `json:"uid"`
	jwt.RegisteredClaims
}

func (s *BodyService) signOAuthState(userID int64) (string, error) {
	claims := oauthStateClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *BodyService) parseOAuthState(state string) (int64, error) {
	token, err := jwt.ParseWithClaims(state, &oauthStateClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return 0, err
	}
	claims, ok := token.Claims.(*oauthStateClaims)
	if !ok || !token.Valid || claims.UserID <= 0 {
		return 0, ErrInvalidOAuthState
	}
	return claims.UserID, nil
}

func validateMeasurement(m domain.BodyMeasurement) error {
	if m.WeightKg == nil && m.BodyFatPct == nil && m.MuscleMassKg == nil && m.WaterPct == nil && m.BMI == nil {
		return fmt.Errorf("%w: at least one metric required", ErrInvalidBodyInput)
	}
	if m.WeightKg != nil && (*m.WeightKg <= 0 || *m.WeightKg >= 500) {
		return fmt.Errorf("%w: weight", ErrInvalidBodyInput)
	}
	if m.BodyFatPct != nil && (*m.BodyFatPct <= 0 || *m.BodyFatPct >= 70) {
		return fmt.Errorf("%w: body fat", ErrInvalidBodyInput)
	}
	if m.MuscleMassKg != nil && (*m.MuscleMassKg <= 0 || *m.MuscleMassKg >= 500) {
		return fmt.Errorf("%w: muscle", ErrInvalidBodyInput)
	}
	if m.WaterPct != nil && (*m.WaterPct <= 0 || *m.WaterPct >= 100) {
		return fmt.Errorf("%w: water", ErrInvalidBodyInput)
	}
	if m.BMI != nil && (*m.BMI <= 0 || *m.BMI >= 100) {
		return fmt.Errorf("%w: bmi", ErrInvalidBodyInput)
	}
	return nil
}

func randomToken(nbytes int) string {
	buf := make([]byte, nbytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
