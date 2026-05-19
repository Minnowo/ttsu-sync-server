package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
	"ttsu-server/src/config"
)

const authCookieName = "auth"

// buildToken creates a signed token encoding userID and the current time.
// Format: base64url(payload) + "." + base64url(HMAC-SHA256(secret, payload))
// where payload = [userID int64 big-endian][issuedAt unix int64 big-endian]
func buildToken(userID int64) string {

	payload := make([]byte, 16)
	binary.BigEndian.PutUint64(payload[0:8], uint64(userID))
	binary.BigEndian.PutUint64(payload[8:16], uint64(time.Now().Unix()))

	mac := hmac.New(sha256.New, config.HMACSecret)
	mac.Write(payload)
	sig := mac.Sum(nil)

	enc := base64.RawURLEncoding
	return enc.EncodeToString(payload) + "." + enc.EncodeToString(sig)
}

// parseToken validates a token produced by buildToken and returns the userID.
func parseToken(token string) (int64, error) {

	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return 0, fmt.Errorf("malformed token")
	}

	enc := base64.RawURLEncoding

	payload, err := enc.DecodeString(parts[0])
	if err != nil || len(payload) != 16 {
		return 0, fmt.Errorf("malformed token payload")
	}

	sig, err := enc.DecodeString(parts[1])
	if err != nil {
		return 0, fmt.Errorf("malformed token signature")
	}

	mac := hmac.New(sha256.New, config.HMACSecret)
	mac.Write(payload)
	expected := mac.Sum(nil)

	if !hmac.Equal(sig, expected) {
		return 0, fmt.Errorf("invalid token signature")
	}

	userID := int64(binary.BigEndian.Uint64(payload[0:8]))
	return userID, nil
}
