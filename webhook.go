package paymenku

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// VerifyWebhook memverifikasi header X-PaymenKu-Signature.
// Rumus: HMAC-SHA256(timestamp + "." + rawBody, secret) dalam hex.
//
// rawBody harus body mentah persis seperti diterima, sebelum di-parse JSON.
func VerifyWebhook(rawBody []byte, timestamp, signature, secret string) bool {
	if timestamp == "" || signature == "" || secret == "" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))

	return subtle.ConstantTimeCompare([]byte(expected), []byte(signature)) == 1
}
