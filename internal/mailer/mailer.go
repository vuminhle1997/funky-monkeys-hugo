// Package mailer defines the domain model and TLS SMTP delivery implementation for booking inquiries.
package mailer

import "context"

// ContactMessage represents a validated booking or contact inquiry.
type ContactMessage struct {
	Name          string
	Email         string
	Phone         string
	EventDate     string
	EventLocation string
	ActInterest   string
	Message       string
	Lang          string
}

// Sender transmits a validated contact inquiry to the destination inbox.
type Sender interface {
	Send(ctx context.Context, msg ContactMessage) error
}
