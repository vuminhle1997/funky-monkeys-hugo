package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"funky-monkeys-hugo/internal/mailer"
)

type mockSender struct {
	called int
	last   mailer.ContactMessage
	err    error
}

func (m *mockSender) Send(_ context.Context, msg mailer.ContactMessage) error {
	m.called++
	m.last = msg
	return m.err
}

func newTestServer(t *testing.T, sender mailer.Sender, rpm int) http.Handler {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	limiter := NewRateLimiter(ctx, rpm)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewHandler(sender, limiter, logger)
	return NewRouter(h, []string{"https://www.funky-monkeys.show"})
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &mockSender{}, 10)
	req := httptest.NewRequest(http.MethodGet, "/healthz", http.NoBody)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
}

func TestContactEndpoints(t *testing.T) {
	t.Parallel()

	validBody := `{
		"name": "Lisa Hoffmann",
		"email": "lisa@agency-berlin.de",
		"phone": "+49 30 5550199",
		"eventDate": "2027-09-14",
		"eventLocation": "Berlin Adlon",
		"actInterest": "The Show Waiters",
		"message": "Wir planen eine Gala für 180 Gäste in Berlin.",
		"privacyConsent": true,
		"lang": "de"
	}`

	cases := []struct {
		name       string
		body       string
		senderErr  error
		wantCode   int
		wantCalled int
	}{
		{
			name:       "valid booking inquiry",
			body:       validBody,
			wantCode:   http.StatusAccepted,
			wantCalled: 1,
		},
		{
			name:       "honeypot silently accepted without sending",
			body:       `{"name":"Bot","email":"bot@example.com","message":"Spam offer for your site","privacyConsent":true,"website":"https://spam.example"}`,
			wantCode:   http.StatusAccepted,
			wantCalled: 0,
		},
		{
			name:       "unknown json field rejected",
			body:       `{"name":"Lisa","email":"lisa@example.com","message":"Valid length message here","privacyConsent":true,"unexpected":123}`,
			wantCode:   http.StatusBadRequest,
			wantCalled: 0,
		},
		{
			name:       "missing privacy consent rejected",
			body:       `{"name":"Lisa","email":"lisa@example.com","message":"Valid length message here","privacyConsent":false}`,
			wantCode:   http.StatusBadRequest,
			wantCalled: 0,
		},
		{
			name:       "invalid email rejected",
			body:       `{"name":"Lisa","email":"not-an-email","message":"Valid length message here","privacyConsent":true}`,
			wantCode:   http.StatusBadRequest,
			wantCalled: 0,
		},
		{
			name:       "oversized payload rejected",
			body:       `{"name":"Lisa","email":"lisa@example.com","message":"` + strings.Repeat("a", 34*1024) + `","privacyConsent":true}`,
			wantCode:   http.StatusRequestEntityTooLarge,
			wantCalled: 0,
		},
		{
			name:       "smtp failure returns 502",
			body:       validBody,
			senderErr:  errors.New("dial timeout"),
			wantCode:   http.StatusBadGateway,
			wantCalled: 1,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sender := &mockSender{err: tc.senderErr}
			srv := newTestServer(t, sender, 20)

			req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = "198.51.100.10:12345"

			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("got status %d, want %d (body: %s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if sender.called != tc.wantCalled {
				t.Fatalf("sender called %d times, want %d", sender.called, tc.wantCalled)
			}
		})
	}
}

func TestContactRateLimiting(t *testing.T) {
	t.Parallel()

	sender := &mockSender{}
	srv := newTestServer(t, sender, 2)
	body := `{"name":"Max","email":"max@example.com","message":"Test inquiry with enough characters.","privacyConsent":true}`

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(body))
		req.RemoteAddr = "203.0.113.5:5000"
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("request %d got %d, want 202", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(body))
	req.RemoteAddr = "203.0.113.5:5000"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on third request, got %d", rec.Code)
	}
}

func TestCORSHeaders(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &mockSender{}, 10)
	req := httptest.NewRequest(http.MethodOptions, "/api/contact", http.NoBody)
	req.Header.Set("Origin", "https://www.funky-monkeys.show")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got status %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://www.funky-monkeys.show" {
		t.Fatalf("got Allow-Origin %q", got)
	}

	var unused map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &unused)
}
