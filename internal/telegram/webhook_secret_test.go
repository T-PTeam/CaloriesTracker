package telegram

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebhookSecretTokenPassthrough(t *testing.T) {
	got := WebhookSecretToken("abc_DEF-123")
	if got != "abc_DEF-123" {
		t.Fatalf("got %s", got)
	}
}

func TestWebhookSecretTokenHashesInvalid(t *testing.T) {
	got := WebhookSecretToken("has space")
	if len(got) != 64 {
		t.Fatalf("expected sha256 hex, got %s", got)
	}
}

func TestWebhookRejectsMissingSecret(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "", "secret", slog.Default())
	req := httptest.NewRequest(http.MethodPost, "/telegram/webhook", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestWebhookAcceptsMatchingSecret(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, "", "secret", slog.Default())
	req := httptest.NewRequest(http.MethodPost, "/telegram/webhook", strings.NewReader(`{"update_id":1}`))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "secret")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}
