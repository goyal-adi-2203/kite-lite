import PageShell from "../PageShell";
import { Button, Stack, TextField } from "@mui/material";

export default function VerifyEmailPage() {
	return (
		<PageShell title="Verify Email">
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
