// Package stripewebhooks handles Stripe webhooks in Laravel Go applications.
package stripewebhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalidSignature = errors.New("stripe webhooks: invalid signature")
	ErrSigningSecret    = errors.New("stripe webhooks: signing secret is empty")
)

// SignatureValidator verifies the original body, including every v1 rotation signature.
// Its zero value enables verification with a five-minute timestamp tolerance.
type SignatureValidator struct {
	SkipVerification bool
	Tolerance        time.Duration
}

// VerifyAt rejects stale and future timestamps outside the configured tolerance.
// A zero tolerance selects five minutes, not unlimited replay acceptance.
func (v SignatureValidator) VerifyAt(body []byte, header, secret string, now time.Time) error {
	if v.SkipVerification {
		return nil
	}
	if strings.TrimSpace(secret) == "" {
		return ErrSigningSecret
	}
	tolerance := v.Tolerance
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	var timestamp string
	for part := range strings.SplitSeq(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok && key == "t" {
			if timestamp != "" || value == "" {
				return ErrInvalidSignature
			}
			timestamp = value
		}
	}
	if timestamp == "" || strings.IndexFunc(timestamp, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ErrInvalidSignature
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrInvalidSignature
	}
	// Sub saturates on overflow, so even an extreme timestamp cannot wrap into the window.
	age := now.Sub(time.Unix(seconds, 0))
	if age > tolerance || age < -tolerance || tolerance < 0 {
		return ErrInvalidSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := mac.Sum(nil)
	for part := range strings.SplitSeq(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || key != "v1" {
			continue
		}
		signature, err := hex.DecodeString(value)
		if err == nil && hmac.Equal(signature, expected) {
			return nil
		}
	}
	return ErrInvalidSignature
}
