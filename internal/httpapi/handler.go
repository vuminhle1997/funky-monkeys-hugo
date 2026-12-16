package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"funky-monkeys-hugo/internal/mailer"
)

const maxContactBodyBytes = 32 * 1024 // 32 KB

type contactRequest struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	EventDate      string `json:"eventDate"`
	EventLocation  string `json:"eventLocation"`
	ActInterest    string `json:"actInterest"`
	Message        string `json:"message"`
	PrivacyConsent bool   `json:"privacyConsent"`
	Lang           string `json:"lang"`
	Website        string `json:"website"` // Honeypot field (must remain empty for humans)
}

type apiResponse struct {
	Status  string            `json:"status"`
	Message string            `json:"message,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// Handler serves health and contact endpoints without persisting or logging PII.
type Handler struct {
	sender  mailer.Sender
	limiter *RateLimiter
	logger  *slog.Logger
}

// NewHandler constructs a Handler with its required dependencies.
func NewHandler(sender mailer.Sender, limiter *RateLimiter, logger *slog.Logger) *Handler {
	return &Handler{
		sender:  sender,
		limiter: limiter,
		logger:  logger,
	}
}

// Healthz responds with 200 OK for container and proxy healthchecks.
func (h *Handler) Healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, apiResponse{Status: "ok"})
}

// Contact validates incoming booking inquiries, filters bots, applies rate limits, and dispatches SMTP mail.
func (h *Handler) Contact(w http.ResponseWriter, r *http.Request) {
	clientKey := clientIPKey(r)
	if h.limiter != nil && !h.limiter.Allow(clientKey) {
		writeJSON(w, http.StatusTooManyRequests, apiResponse{
			Status:  "error",
			Message: "rate_limit_exceeded",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxContactBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req contactRequest
	if err := dec.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, apiResponse{
				Status:  "error",
				Message: "payload_too_large",
			})
			return
		}
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Status:  "error",
			Message: "invalid_json",
		})
		return
	}

	// Reject trailing tokens after the primary JSON object.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Status:  "error",
			Message: "invalid_json",
		})
		return
	}

	// Silent drop on honeypot hit so automated bots do not adapt.
	if strings.TrimSpace(req.Website) != "" {
		writeJSON(w, http.StatusAccepted, apiResponse{
			Status:  "accepted",
			Message: "inquiry_received",
		})
		return
	}

	if fieldErrors := validateContactRequest(&req); len(fieldErrors) > 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			Status:  "error",
			Message: "validation_failed",
			Errors:  fieldErrors,
		})
		return
	}

	msg := mailer.ContactMessage{
		Name:          strings.TrimSpace(req.Name),
		Email:         strings.TrimSpace(req.Email),
		Phone:         strings.TrimSpace(req.Phone),
		EventDate:     strings.TrimSpace(req.EventDate),
		EventLocation: strings.TrimSpace(req.EventLocation),
		ActInterest:   strings.TrimSpace(req.ActInterest),
		Message:       strings.TrimSpace(req.Message),
		Lang:          normalizeLang(req.Lang),
	}

	if err := h.sender.Send(r.Context(), msg); err != nil {
		if h.logger != nil {
			h.logger.Error("smtp_delivery_failed", slog.String("error", err.Error()))
		}
		writeJSON(w, http.StatusBadGateway, apiResponse{
			Status:  "error",
			Message: "delivery_failed",
		})
		return
	}

	writeJSON(w, http.StatusAccepted, apiResponse{
		Status:  "accepted",
		Message: "inquiry_sent",
	})
}

func validateContactRequest(req *contactRequest) map[string]string {
	errs := make(map[string]string)

	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) < 2 || utf8.RuneCountInString(name) > 120 {
		errs["name"] = "invalid_name"
	}

	email := strings.TrimSpace(req.Email)
	if email == "" || utf8.RuneCountInString(email) > 254 {
		errs["email"] = "invalid_email"
	} else {
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || !strings.Contains(email, ".") {
			errs["email"] = "invalid_email"
		}
	}

	if utf8.RuneCountInString(strings.TrimSpace(req.Phone)) > 40 {
		errs["phone"] = "invalid_phone"
	}
	if utf8.RuneCountInString(strings.TrimSpace(req.EventDate)) > 40 {
		errs["eventDate"] = "invalid_event_date"
	}
	if utf8.RuneCountInString(strings.TrimSpace(req.EventLocation)) > 160 {
		errs["eventLocation"] = "invalid_event_location"
	}
	if utf8.RuneCountInString(strings.TrimSpace(req.ActInterest)) > 120 {
		errs["actInterest"] = "invalid_act_interest"
	}

	message := strings.TrimSpace(req.Message)
	if utf8.RuneCountInString(message) < 10 || utf8.RuneCountInString(message) > 5000 {
		errs["message"] = "invalid_message"
	}

	if !req.PrivacyConsent {
		errs["privacyConsent"] = "consent_required"
	}

	return errs
}

func normalizeLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en":
		return "en"
	default:
		return "de"
	}
}

func clientIPKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
