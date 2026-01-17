package templates

import "fmt"

func ForgotPasswordTemplate(resetLink string) string {
	
	return fmt.Sprintf(
		`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Reset Your Password</title>
</head>
<body style="margin:0; padding:0; background-color:#f4f6f8; font-family:Arial, Helvetica, sans-serif;">

  <table width="100%%" cellpadding="0" cellspacing="0">
    <tr>
      <td align="center" style="padding:40px 0;">
        
        <!-- Card -->
        <table width="100%%" max-width="600px" cellpadding="0" cellspacing="0"
          style="background:#ffffff; border-radius:12px; padding:32px; max-width:600px; box-shadow:0 8px 24px rgba(0,0,0,0.08);">

          <!-- Logo / Title -->
          <tr>
            <td align="center" style="padding-bottom:20px;">
              <h1 style="margin:0; font-size:24px; color:#111827;">
                Reset your password
              </h1>
            </td>
          </tr>

          <!-- Message -->
          <tr>
            <td style="padding:10px 0; color:#374151; font-size:16px; line-height:1.6;">
              Hi 👋,
              <br><br>
              We received a request to reset your password. Click the button below to set a new password.
            </td>
          </tr>

          <!-- Button -->
          <tr>
            <td align="center" style="padding:30px 0;">
              <a href="%s"
                style="
                  background:#2563eb;
                  color:#ffffff;
                  text-decoration:none;
                  padding:14px 28px;
                  border-radius:8px;
                  font-size:16px;
                  font-weight:bold;
                  display:inline-block;
                ">
                Reset Password
              </a>
            </td>
          </tr>

          <!-- Warning -->
          <tr>
            <td style="color:#6b7280; font-size:14px; line-height:1.6;">
              This link will expire in <strong>1 hour</strong>.
              <br><br>
              If you didn’t request a password reset, you can safely ignore this email.
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding-top:30px; border-top:1px solid #e5e7eb; color:#9ca3af; font-size:13px;" align="center">
              © 2026 YourApp. All rights reserved.
            </td>
          </tr>

        </table>

      </td>
    </tr>
  </table>

</body>
</html>`)

}
