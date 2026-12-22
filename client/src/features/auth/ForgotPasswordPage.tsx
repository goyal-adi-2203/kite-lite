import PageShell from "../PageShell";
import { Stack } from "@mui/material";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";

export default function ForgotPasswordPage() {
	return (
		<PageShell
			title="Forgot password"
			description="Enter your email to receive a password reset code."
		>
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<TextField label="Email" type="email" />
				<Button variant="contained">Send reset OTP</Button>
			</Stack>
		</PageShell>
	);
}
