package mailer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// SMTPConfig configures the TLS SMTP client.
type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
	To   string
}

// SMTPSender delivers booking emails over TLS-encrypted SMTP (implicit TLS on 465 or STARTTLS on 587).
type SMTPSender struct {
	cfg SMTPConfig
}

// NewSMTPSender constructs an SMTPSender after checking basic required fields.
func NewSMTPSender(cfg SMTPConfig) (*SMTPSender, error) {
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, errors.New("smtp host is required")
	}
	if strings.TrimSpace(cfg.From) == "" {
		return nil, errors.New("smtp from address is required")
	}
	if strings.TrimSpace(cfg.To) == "" {
		return nil, errors.New("smtp to address is required")
	}
	return &SMTPSender{cfg: cfg}, nil
}

// DryRunSender is a no-op Sender used exclusively when DRY_RUN=true in local development.
type DryRunSender struct{}

// Send validates message formatting without transmitting over the network or logging PII.
func (DryRunSender) Send(ctx context.Context, msg ContactMessage) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("dry-run send canceled: %w", err)
	}
	_ = buildRFC5322Message("noreply@funky-monkeys.show", "hi@funky-monkeys.de", msg)
	return nil
}

// Send connects to the configured SMTP server using TLS 1.2+ and transmits the booking inquiry.
func (s *SMTPSender) Send(ctx context.Context, msg ContactMessage) error {
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	tlsCfg := &tls.Config{
		ServerName: s.cfg.Host,
		MinVersion: tls.VersionTLS12,
	}

	var conn net.Conn
	var err error
	dialer := &net.Dialer{Timeout: 10 * time.Second}

	if s.cfg.Port == 465 {
		tlsDialer := &tls.Dialer{NetDialer: dialer, Config: tlsCfg}
		conn, err = tlsDialer.DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("dial smtp %s: %w", addr, err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	}

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("create smtp client: %w", err)
	}
	defer func() {
		_ = client.Close()
	}()

	if s.cfg.Port != 465 {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("smtp server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("smtp STARTTLS: %w", err)
		}
	}

	if s.cfg.User != "" {
		auth := smtp.PlainAuth("", s.cfg.User, s.cfg.Pass, s.cfg.Host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	from := sanitizeHeader(s.cfg.From)
	to := sanitizeHeader(s.cfg.To)

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp RCPT TO: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}

	raw := buildRFC5322Message(from, to, msg)
	if _, err := w.Write(raw); err != nil {
		_ = w.Close()
		return fmt.Errorf("write smtp payload: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("finalize smtp payload: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("smtp QUIT: %w", err)
	}

	return nil
}

// sanitizeHeader strips CR and LF bytes to prevent SMTP header injection.
func sanitizeHeader(v string) string {
	replacer := strings.NewReplacer("\r", "", "\n", "")
	return strings.TrimSpace(replacer.Replace(v))
}

func buildRFC5322Message(from, to string, msg ContactMessage) []byte {
	cleanName := sanitizeHeader(msg.Name)
	cleanEmail := sanitizeHeader(msg.Email)
	cleanPhone := sanitizeHeader(msg.Phone)
	cleanDate := sanitizeHeader(msg.EventDate)
	cleanLocation := sanitizeHeader(msg.EventLocation)
	cleanAct := sanitizeHeader(msg.ActInterest)
	cleanLang := sanitizeHeader(msg.Lang)
	if cleanLang == "" {
		cleanLang = "de"
	}

	subject := "Neue Show-Anfrage via funky-monkeys.show"
	if cleanAct != "" {
		subject = fmt.Sprintf("Show-Anfrage (%s) via funky-monkeys.show", cleanAct)
	}

	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	if cleanEmail != "" {
		b.WriteString("Reply-To: " + cleanEmail + "\r\n")
	}
	b.WriteString("Subject: " + sanitizeHeader(subject) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("\r\n")
	b.WriteString("Neue Booking-Anfrage über funky-monkeys.show\r\n")
	b.WriteString("===========================================\r\n")
	b.WriteString("Name:          " + cleanName + "\r\n")
	b.WriteString("E-Mail:        " + cleanEmail + "\r\n")
	if cleanPhone != "" {
		b.WriteString("Telefon:       " + cleanPhone + "\r\n")
	}
	if cleanDate != "" {
		b.WriteString("Event-Datum:   " + cleanDate + "\r\n")
	}
	if cleanLocation != "" {
		b.WriteString("Ort / Venue:   " + cleanLocation + "\r\n")
	}
	if cleanAct != "" {
		b.WriteString("Show / Act:    " + cleanAct + "\r\n")
	}
	b.WriteString("Sprache:       " + cleanLang + "\r\n")
	b.WriteString("\r\nNachricht:\r\n")
	b.WriteString(strings.ReplaceAll(msg.Message, "\r\n", "\n"))
	b.WriteString("\r\n")

	return []byte(b.String())
}
