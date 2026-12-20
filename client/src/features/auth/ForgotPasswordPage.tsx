import PageShell from "../PageShell";
import { Button, Stack, TextField } from "@mui/material";

export default function ForgotPasswordPage() {
	return (
		<PageShell title="Forgot Password">
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<TextField label="Email" type="email" />
				<Button variant="contained">Send reset OTP</Button>
			</Stack>
		</PageShell>
	);
}
