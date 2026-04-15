package email

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"

	"backend/config"
)

func SendOTPEmail(toEmail string, otp string) error {
	from := config.GetEnv("SMTP_EMAIL")
	password := config.GetEnv("SMTP_PASSWORD")
	baseURL := config.GetEnv("APP_BASE_URL") // e.g. "http://localhost:8080" locally

	// Catch missing env vars immediately — this is the #1 silent killer
	if from == "" {
		return fmt.Errorf("SMTP_EMAIL env var is not set")
	}
	if password == "" {
		return fmt.Errorf("SMTP_PASSWORD env var is not set")
	}
	if baseURL == "" {
		return fmt.Errorf("APP_BASE_URL env var is not set")
	}

	log.Printf("[SendOTPEmail] sending to=%s from=%s host=smtp.gmail.com:587", toEmail, from)

	smtpHost := "smtp.gmail.com"
	smtpPort := "587"
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)

	confirmLink := fmt.Sprintf("%s/confirm?token=%s", baseURL, otp)

	msg := []byte(
		"From: " + from + "\r\n" +
			"To: " + toEmail + "\r\n" +
			"Subject: Your Chatbot Login Link\r\n" +
			"\r\n" +
			"Click the link below to log in:\r\n\r\n" +
			confirmLink + "\r\n\r\n" +
			"This link is valid for 10 minutes.\r\n" +
			"If you did not request this, ignore this email.\r\n",
	)

	// Step 1: Dial
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("dial smtp.gmail.com:587 failed: %w", err)
	}
	defer client.Close()

	// Step 2: STARTTLS (must happen before AUTH on port 587)
	tlsConfig := &tls.Config{
		ServerName:         smtpHost,
		InsecureSkipVerify: false,
	}
	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("STARTTLS failed: %w", err)
	}

	// Step 3: Authenticate
	// smtp.PlainAuth is safe here because we are now inside a TLS tunnel.
	// IMPORTANT: password must be a Gmail App Password, not your real Gmail password.
	// Generate one at: myaccount.google.com → Security → 2-Step Verification → App Passwords
	auth := smtp.PlainAuth("", from, password, smtpHost)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("auth failed (is SMTP_PASSWORD a Gmail App Password?): %w", err)
	}

	// Step 4: Envelope
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("RCPT TO failed: %w", err)
	}

	// Step 5: Body
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA command failed: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		return fmt.Errorf("writing message body failed: %w", err)
	}
	if err = w.Close(); err != nil {
		return fmt.Errorf("closing DATA writer failed: %w", err)
	}

	if err := client.Quit(); err != nil {
		return fmt.Errorf("QUIT failed: %w", err)
	}

	log.Printf("[SendOTPEmail] successfully sent to=%s", toEmail)
	return nil
}