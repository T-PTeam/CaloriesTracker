package telegram

import (
	"crypto/sha256"
	"encoding/hex"
)

func WebhookSecretToken(apiSecret string) string {
	if apiSecret == "" {
		return ""
	}
	if len(apiSecret) <= 256 && telegramTokenCharset(apiSecret) {
		return apiSecret
	}
	sum := sha256.Sum256([]byte(apiSecret))
	return hex.EncodeToString(sum[:])
}

func telegramTokenCharset(value string) bool {
	for _, r := range value {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-':
			continue
		default:
			return false
		}
	}
	return true
}
