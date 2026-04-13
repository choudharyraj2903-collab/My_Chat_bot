package email

import (
    "fmt"
    "log"
    "net/smtp"
    "backend/config"
)

// SendConfirmation sends a confirmation email. Credentials and SMTP host/port are read from environment.
func SendConfirmation(to, url string) {
    from := config.GetEnv("EMAIL_FROM")
    password := config.GetEnv("EMAIL_PASSWORD")
    smtpHost := config.GetEnv("SMTP_HOST")
    smtpPort := config.GetEnv("SMTP_PORT")

    // For local testing (MailHog on localhost:1025) we don't require a password.
    if from == "" || smtpHost == "" || smtpPort == "" {
        log.Printf("email send skipped: missing required email configuration (from/smtpHost/smtpPort). from='%s', smtpHost='%s', smtpPort='%s'", from, smtpHost, smtpPort)
        return
    }

    needAuth := true
    if smtpHost == "localhost" || smtpPort == "1025" {
        needAuth = false
    }
    if needAuth && password == "" {
        log.Printf("email send skipped: missing SMTP password for remote SMTP server %s:%s", smtpHost, smtpPort)
        return
    }

    subject := "Confirm your email"
    body := fmt.Sprintf("Click this link to confirm your email: %s", url)
    msg := []byte(fmt.Sprintf("Subject: %s\r\n\r\n%s", subject, body))

    var auth smtp.Auth
    // For local testing with MailHog (usually on localhost:1025) don't use auth
    if smtpHost == "localhost" || smtpPort == "1025" {
        auth = nil
    } else {
        auth = smtp.PlainAuth("", from, password, smtpHost)
    }

    err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, msg)
    if err != nil {
        log.Printf("Failed to send email to %s: %v", to, err)
    } else {
        log.Printf("Email queued to %s", to)
    }
}