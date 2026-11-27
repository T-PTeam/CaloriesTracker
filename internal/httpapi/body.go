package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/root1/calories-tracker/internal/domain"
	"github.com/root1/calories-tracker/internal/service"
)

func (a *API) handleBodyStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	status, err := a.body.Status(r.Context(), userID)
	if err != nil {
		a.logger.Error("body status", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load health status")
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *API) handleListBodyMeasurements(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	from, to, err := parseDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := a.body.List(r.Context(), userID, from, to)
	if err != nil {
		a.logger.Error("list body", "err", err)
		writeError(w, http.StatusInternalServerError, "failed to load measurements")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"measurements": items})
}

func (a *API) handleCreateBodyMeasurement(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body struct {
		RecordedAt   string   `json:"recorded_at"`
		WeightKg     *float64 `json:"weight_kg"`
		BodyFatPct   *float64 `json:"body_fat_pct"`
		MuscleMassKg *float64 `json:"muscle_mass_kg"`
		WaterPct     *float64 `json:"water_pct"`
		BMI          *float64 `json:"bmi"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	m := domain.BodyMeasurement{
		WeightKg:     body.WeightKg,
		BodyFatPct:   body.BodyFatPct,
		MuscleMassKg: body.MuscleMassKg,
		WaterPct:     body.WaterPct,
		BMI:          body.BMI,
	}
	if body.RecordedAt != "" {
		at, err := time.Parse(time.RFC3339, body.RecordedAt)
		if err != nil {
			at, err = time.Parse("2006-01-02", body.RecordedAt)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid recorded_at")
				return
			}
		}
		m.RecordedAt = at.UTC()
	}
	saved, err := a.body.CreateManual(r.Context(), userID, m)
	if err != nil {
		if errors.Is(err, service.ErrInvalidBodyInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to save measurement")
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (a *API) handleDeleteBodyMeasurement(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := a.body.Delete(r.Context(), userID, id); err != nil {
		writeError(w, http.StatusNotFound, "measurement not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleGoogleConnect(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	url, err := a.body.GoogleConnectURL(userID)
	if err != nil {
		if errors.Is(err, service.ErrHealthNotConfigured) {
			writeError(w, http.StatusServiceUnavailable, "google fit is not configured")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to start google connect")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (a *API) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || state == "" {
		http.Redirect(w, r, a.body.WebAppRedirect("google_error"), http.StatusFound)
		return
	}
	_, err := a.body.HandleGoogleCallback(r.Context(), code, state)
	if err != nil {
		a.logger.Error("google callback", "err", err)
		http.Redirect(w, r, a.body.WebAppRedirect("google_error"), http.StatusFound)
		return
	}
	http.Redirect(w, r, a.body.WebAppRedirect("google_connected"), http.StatusFound)
}

func (a *API) handleGoogleSync(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	count, err := a.body.SyncGoogle(r.Context(), userID, 90)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrHealthNotConfigured):
			writeError(w, http.StatusServiceUnavailable, "google fit is not configured")
		case errors.Is(err, service.ErrHealthNotConnected):
			writeError(w, http.StatusBadRequest, "google fit is not connected")
		default:
			a.logger.Error("google sync", "err", err)
			writeError(w, http.StatusBadRequest, "google sync failed")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"imported": count})
}

func (a *API) handleGoogleDisconnect(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := a.body.DisconnectGoogle(r.Context(), userID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to disconnect")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleAppleEnable(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	status, err := a.body.EnableApple(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to enable apple health")
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *API) handleAppleDisconnect(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := a.body.DisconnectApple(r.Context(), userID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to disconnect")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleAppleIngest(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	if token == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body struct {
		RecordedAt   string   `json:"recorded_at"`
		WeightKg     *float64 `json:"weight_kg"`
		BodyFatPct   *float64 `json:"body_fat_pct"`
		MuscleMassKg *float64 `json:"muscle_mass_kg"`
		WaterPct     *float64 `json:"water_pct"`
		BMI          *float64 `json:"bmi"`
		ExternalID   string   `json:"external_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	m := domain.BodyMeasurement{
		WeightKg:     body.WeightKg,
		BodyFatPct:   body.BodyFatPct,
		MuscleMassKg: body.MuscleMassKg,
		WaterPct:     body.WaterPct,
		BMI:          body.BMI,
		ExternalID:   body.ExternalID,
	}
	if body.RecordedAt != "" {
		at, err := time.Parse(time.RFC3339, body.RecordedAt)
		if err != nil {
			at, err = time.Parse("2006-01-02", body.RecordedAt)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid recorded_at")
				return
			}
		}
		m.RecordedAt = at.UTC()
	}
	saved, err := a.body.IngestApple(r.Context(), token, m)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrHealthNotConnected):
			writeError(w, http.StatusUnauthorized, "unauthorized")
		case errors.Is(err, service.ErrInvalidBodyInput):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			a.logger.Error("apple ingest", "err", err)
			writeError(w, http.StatusInternalServerError, "ingest failed")
		}
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	parts := strings.SplitN(header, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	if key := strings.TrimSpace(r.Header.Get("X-Api-Key")); key != "" {
		return key
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}
