package lib

import (
	"os"

	"github.com/joshuaikechukwuodoh/fiber-social-api/templates"
	"github.com/resend/resend-go/v2"
)

func SendEmail(email string, resetLink string) error {
	apiKey := os.Getenv("RESEND_API_KEY")

	client := resend.NewClient(apiKey)

	params := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{email},
		Subject: "Reset your password",
		Html:    templates.ForgotPasswordTemplate(resetLink),
	}

	_, err := client.Emails.Send(params)
	return err
}
