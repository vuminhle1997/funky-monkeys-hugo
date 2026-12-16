package mailer

import (
	"strings"
	"testing"
)

func TestSanitizeHeaderStripsCRLF(t *testing.T) {
	t.Parallel()

	input := "Max Mustermann\r\nBcc: attacker@evil.example\nX-Injected: yes"
	got := sanitizeHeader(input)
	if strings.ContainsAny(got, "\r\n") {
		t.Fatalf("expected CR/LF to be stripped, got %q", got)
	}
	want := "Max MustermannBcc: attacker@evil.exampleX-Injected: yes"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuildRFC5322Message(t *testing.T) {
	t.Parallel()

	raw := string(buildRFC5322Message("noreply@funky-monkeys.show", "hi@funky-monkeys.de", ContactMessage{
		Name:          "Julia Weber\r\nCc: bad@evil.com",
		Email:         "julia@example.com\n",
		Phone:         "+49 30 123456",
		EventDate:     "2027-06-18",
		EventLocation: "Berlin Kraftwerk",
		ActInterest:   "Groove",
		Message:       "Wir planen ein Sommerfest für 250 Gäste.",
		Lang:          "de",
	}))

	if !strings.Contains(raw, "From: noreply@funky-monkeys.show\r\n") {
		t.Errorf("missing From header in %q", raw)
	}
	if !strings.Contains(raw, "Reply-To: julia@example.com\r\n") {
		t.Errorf("missing sanitized Reply-To header in %q", raw)
	}
	if !strings.Contains(raw, "Subject: Show-Anfrage (Groove) via funky-monkeys.show\r\n") {
		t.Errorf("missing expected Subject header in %q", raw)
	}
	if strings.Contains(raw, "\r\nCc: bad@evil.com") {
		t.Errorf("header injection leaked into message: %q", raw)
	}
}
