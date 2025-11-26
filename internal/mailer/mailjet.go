package mailer

import (
	"fmt"

	"github.com/mailjet/mailjet-apiv3-go/v4"
)

type MailjetService struct {
	client    *mailjet.Client
	fromEmail string
	fromName  string
}

func NewMailjetService(apiKey, secretKey, fromEmail, fromName string) Mailer {
	client := mailjet.NewMailjetClient(apiKey, secretKey)

	return &MailjetService{
		client:    client,
		fromEmail: fromEmail,
		fromName:  fromName,
	}
}

func (s *MailjetService) send(toEmail, subject, htmlBody string) error {
	messagesInfo := []mailjet.InfoMessagesV31{
		{
			From: &mailjet.RecipientV31{
				Email: s.fromEmail,
				Name:  s.fromName,
			},
			To: &mailjet.RecipientsV31{
				mailjet.RecipientV31{
					Email: toEmail,
				},
			},
			Subject:     subject,
			HTMLPart:    htmlBody,
			TrackClicks: "disabled",
		},
	}

	messages := mailjet.MessagesV31{Info: messagesInfo}
	_, err := s.client.SendMailV31(&messages)
	return err
}

func (s *MailjetService) SendConfirmation(to string, payload ConfirmationPayload) error {
	body := fmt.Sprintf(`
		<h3>Welcome, %s!</h3>
		<p>Please confirm your account created at %s.</p>
		<a href="%s">Confirm Email</a>
	`, payload.Name, payload.Time, payload.Link)

	return s.send(to, "Confirm your registration", body)
}

func (s *MailjetService) SendRecovery(to string, payload RecoveryPayload) error {
	body := fmt.Sprintf(`
		<h3>Hello %s,</h3>
		<p>You requested a password reset at %s.</p>
		<a href="%s">Recover Password</a>
	`, payload.Name, payload.Time, payload.Link)

	return s.send(to, "Password Recovery", body)
}
