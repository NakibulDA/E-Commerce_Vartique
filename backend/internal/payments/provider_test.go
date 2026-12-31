package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func TestVerifyStripeSignature(t *testing.T) {
	secret, body, now := "whsec_test", []byte(`{"id":"evt_1"}`), time.Unix(1700000000, 0)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", now.Unix(), body)))
	header := fmt.Sprintf("t=%d,v1=%s", now.Unix(), hex.EncodeToString(mac.Sum(nil)))
	if err := VerifyStripeSignature(body, header, secret, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if VerifyStripeSignature([]byte(`{"id":"evt_2"}`), header, secret, now) == nil {
		t.Fatal("tampered payload accepted")
	}
	if VerifyStripeSignature(body, header, secret, now.Add(10*time.Minute)) == nil {
		t.Fatal("stale signature accepted")
	}
}
