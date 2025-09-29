package services

import (
	"fmt"
	"os"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type SendGridMailSender struct{}

func (s SendGridMailSender) SendActivationMail(to, token string) error {
	from := mail.NewEmail("Email Activator", os.Getenv("FROM_EMAIL"))
	subject := "Activate your account"
	toEmail := mail.NewEmail("", to)

	baseURL := os.Getenv("PUBLIC_DOMAIN")
	if baseURL == "" {
		baseURL = "http://localhost:8080" // fallback
	}

	// Activation link
	link := fmt.Sprintf("%s/activate?token=%s", baseURL, token)
	plainTextContent := "Click this link to activate your account: " + link
	htmlContent := fmt.Sprintf("<p>Click <a href=\"%s\">here</a> to activate your account.</p>", link)

	// SendGrid message
	message := mail.NewSingleEmail(from, subject, toEmail, plainTextContent, htmlContent)
	client := sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY"))

	// Mail gönder
	_, err := client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send activation mail: %w", err)
	}

	return nil
}
