package stripewebhooks_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	stripewebhooks "github.com/spatie/laravel-stripe-webhooks-go"
)

// The fixture comes from the Rust port and was computed with Python's hmac module.
const signedBody = `{"id":"evt_17", "type":"invoice.paid"}`
const signedHeader = "t=1700000000,v1=c0d177b14202ccc15eb610af3b9ea1258ec3ff5e93ed3c58ea058046776933fd"

func ExampleSignatureValidator_VerifyAt() {
	body := []byte(`{"id":"evt_17", "type":"invoice.paid"}`)
	header := "t=1700000000,v1=c0d177b14202ccc15eb610af3b9ea1258ec3ff5e93ed3c58ea058046776933fd"
	validator := stripewebhooks.SignatureValidator{}
	err := validator.VerifyAt(body, header, "whsec_fixture", time.Unix(1700000000, 0))
	fmt.Println(err)
	// Output: <nil>
}

func TestSignatureChecksOriginalBytesAndTimestampWindow(t *testing.T) {
	v := stripewebhooks.SignatureValidator{}
	for _, offset := range []int64{-301, -300, 0, 300, 301} {
		err := v.VerifyAt([]byte(signedBody), signedHeader, "whsec_fixture", time.Unix(1700000000+offset, 0))
		valid := offset >= -300 && offset <= 300
		if (err == nil) != valid {
			t.Fatalf("offset %d: error = %v", offset, err)
		}
	}
	for _, test := range []struct {
		name, body, header, secret string
	}{
		{"changed bytes", `{"id":"evt_17","type":"invoice.paid"}`, signedHeader, "whsec_fixture"},
		{"wrong secret", signedBody, signedHeader, "whsec_other"},
		{"missing", signedBody, "", "whsec_fixture"},
		{"non-numeric", signedBody, "t=no,v1=abc", "whsec_fixture"},
		{"old version", signedBody, "t=1700000000,v0=abc", "whsec_fixture"},
		{"bad hex", signedBody, "t=1700000000,v1=zz", "whsec_fixture"},
		{"duplicate timestamp", signedBody, signedHeader + ",t=1700000000", "whsec_fixture"},
		{"overflow", signedBody, "t=18446744073709551616,v1=abc", "whsec_fixture"},
		{"extreme", signedBody, "t=9223372036854775807,v1=abc", "whsec_fixture"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := v.VerifyAt([]byte(test.body), test.header, test.secret, time.Unix(1700000000, 0)); !errors.Is(err, stripewebhooks.ErrInvalidSignature) {
				t.Fatalf("error = %v", err)
			}
		})
	}
	for _, header := range []string{
		signedHeader + ",v1=invalid,v0=untrusted",
		"v1=bad," + signedHeader,
	} {
		if err := v.VerifyAt([]byte(signedBody), header, "whsec_fixture", time.Unix(1700000000, 0)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSignatureConfiguration(t *testing.T) {
	now := time.Unix(1700000000, 0)
	v := stripewebhooks.SignatureValidator{Tolerance: time.Minute}
	if err := v.VerifyAt([]byte(signedBody), signedHeader, "whsec_fixture", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := v.VerifyAt([]byte(signedBody), signedHeader, "whsec_fixture", now.Add(61*time.Second)); !errors.Is(err, stripewebhooks.ErrInvalidSignature) {
		t.Fatalf("error = %v", err)
	}
	for _, secret := range []string{"", " \t\r\n"} {
		if err := v.VerifyAt(nil, "", secret, now); !errors.Is(err, stripewebhooks.ErrSigningSecret) {
			t.Fatalf("error = %v", err)
		}
	}
	v.SkipVerification = true
	if err := v.VerifyAt(nil, "", "", now); err != nil {
		t.Fatal(err)
	}
}
