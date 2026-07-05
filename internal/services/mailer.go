// Package services contains business logic: auth (OTP + sessions) and outbound email.
package services

import (
	"net"
	"net/smtp"
)

// Mailer sends plain-text email. AuthService depends on this interface so tests can substitute fakes.
type Mailer interface {
	Send(to, subject, body string) error
}

// SMTPMailer sends mail through any SMTP server (Mailpit in dev, real provider in prod).
// Username/Password empty means unauthenticated (Mailpit).
type SMTPMailer struct {
	Host     string
	Port     string
	From     string
	Username string
	Password string
}

// Send delivers a plain-text message to a single recipient.
func (m *SMTPMailer) Send(to, subject, body string) error {
	addr := net.JoinHostPort(m.Host, m.Port)
	var auth smtp.Auth
	if m.Username != "" {
		auth = smtp.PlainAuth("", m.Username, m.Password, m.Host)
	}
	return smtp.SendMail(addr, auth, m.From, []string{to}, BuildMessage(m.From, to, subject, body))
}

// BuildMessage assembles an RFC 5322 plain-text message.
func BuildMessage(from, to, subject, body string) []byte {
	return []byte("From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"\r\n" + body + "\r\n")
}
