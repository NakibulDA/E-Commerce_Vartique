// Package payments integrates the payment gateway. Card data never touches this server:
// the browser sends card details straight to Stripe (Stripe.js / Payment Element) and the API
// only stores the PaymentIntent id and status.
package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Intent struct {
	Provider       string `json:"provider"`
	ID             string `json:"id"`
	ClientSecret   string `json:"client_secret,omitempty"`
	PublishableKey string `json:"publishable_key,omitempty"`
	Status         string `json:"status"`
}

type Provider interface {
	Name() string
	CreateIntent(ctx context.Context, amountCents int64, currency, orderNumber string, idempotencyKey string) (*Intent, error)
	Refund(ctx context.Context, intentID string, amountCents int64) (string, error)
}

// Mock is a test-mode provider used when no Stripe keys are configured (development, demos, tests).
type Mock struct{}

func (Mock) Name() string { return "mock" }
func (Mock) CreateIntent(_ context.Context, _ int64, _, orderNumber, _ string) (*Intent, error) {
	return &Intent{Provider: "mock", ID: "mock_pi_" + orderNumber, Status: "requires_confirmation"}, nil
}
func (Mock) Refund(_ context.Context, intentID string, _ int64) (string, error) {
	return "mock_re_" + intentID, nil
}

// Stripe talks to the Stripe REST API directly (no SDK dependency).
type Stripe struct {
	Secret, Publishable string
	Client              *http.Client
}

func (s *Stripe) Name() string { return "stripe" }

func (s *Stripe) call(ctx context.Context, path string, form url.Values, idem string, out any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/"+path, strings.NewReader(form.Encode()))
	req.SetBasicAuth(s.Secret, "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	c := s.Client
	if c == nil {
		c = &http.Client{Timeout: 20 * time.Second}
	}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		return fmt.Errorf("stripe: %s", e.Error.Message)
	}
	return json.Unmarshal(body, out)
}

func (s *Stripe) CreateIntent(ctx context.Context, amountCents int64, currency, orderNumber, idem string) (*Intent, error) {
	f := url.Values{}
	f.Set("amount", strconv.FormatInt(amountCents, 10))
	f.Set("currency", strings.ToLower(currency))
	f.Set("automatic_payment_methods[enabled]", "true")
	f.Set("metadata[order_number]", orderNumber)
	f.Set("description", "Vartique World order "+orderNumber)
	var pi struct {
		ID, ClientSecret, Status string
	}
	var raw map[string]any
	if err := s.call(ctx, "payment_intents", f, idem, &raw); err != nil {
		return nil, err
	}
	pi.ID, _ = raw["id"].(string)
	pi.ClientSecret, _ = raw["client_secret"].(string)
	pi.Status, _ = raw["status"].(string)
	return &Intent{Provider: "stripe", ID: pi.ID, ClientSecret: pi.ClientSecret, PublishableKey: s.Publishable, Status: pi.Status}, nil
}

func (s *Stripe) Refund(ctx context.Context, intentID string, amountCents int64) (string, error) {
	f := url.Values{}
	f.Set("payment_intent", intentID)
	f.Set("amount", strconv.FormatInt(amountCents, 10))
	var raw map[string]any
	if err := s.call(ctx, "refunds", f, "", &raw); err != nil {
		return "", err
	}
	id, _ := raw["id"].(string)
	return id, nil
}

// VerifyStripeSignature checks the Stripe-Signature header (v1 scheme, 5 minute tolerance).
func VerifyStripeSignature(payload []byte, header, secret string, now time.Time) error {
	var ts string
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts = kv[1]
		case "v1":
			sigs = append(sigs, kv[1])
		}
	}
	t, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || len(sigs) == 0 {
		return errors.New("malformed signature header")
	}
	if d := now.Sub(time.Unix(t, 0)); d > 5*time.Minute || d < -5*time.Minute {
		return errors.New("signature timestamp outside tolerance")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "." + string(payload)))
	want := hex.EncodeToString(mac.Sum(nil))
	for _, s := range sigs {
		if hmac.Equal([]byte(s), []byte(want)) {
			return nil
		}
	}
	return errors.New("signature mismatch")
}
