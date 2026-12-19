package email

import (
	"fmt"
	"html"
)

func verificationOTPText(otp string) string {
	return fmt.Sprintf(
		"Your Kite Lite email verification code is %s. It expires in 10 minutes.",
		otp,
	)
}

func verificationOTPHTML(otp string) string {
	safeOTP := html.EscapeString(otp)
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="font-family:Arial,sans-serif;color:#172033">
    <h2>Verify your email</h2>
    <p>Use this code to verify your Kite Lite account:</p>
    <p style="font-size:32px;font-weight:bold;letter-spacing:6px">%s</p>
    <p>This code expires in 1 minute.</p>
  </body>
</html>`, safeOTP)
}

func passwordResetOTPText(otp string) string {
	return fmt.Sprintf("Your Kite Lite password reset code is %s. It expires in 1 minute.", otp)
}

func passwordResetOTPHTML(otp string) string {
	safeOTP := html.EscapeString(otp)
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="font-family:Arial,sans-serif;color:#172033">
    <h2>Reset your password</h2>
    <p>Use this code to reset your Kite Lite password:</p>
    <p style="font-size:32px;font-weight:bold;letter-spacing:6px">%s</p>
    <p>This code expires in 1 minute.</p>
  </body>
</html>`, safeOTP)
}
