import PageShell from "../PageShell";
import { Stack } from "@mui/material";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";

export default function VerifyEmailPage() {
	return (
		<PageShell
			title="Verify your email"
			description="Enter the verification code sent to your email address."
		>
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<TextField
					label="Verification OTP"
					slotProps={{ htmlInput: { maxLength: 6 } }}
				/>
				<Button variant="contained">Verify email</Button>
			</Stack>
		</PageShell>
	);
}
