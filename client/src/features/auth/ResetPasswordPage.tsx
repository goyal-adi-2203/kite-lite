import PageShell from "../PageShell";
import { Button, Stack, TextField } from "@mui/material";

export default function ResetPasswordPage() {
	return (
		<PageShell title="Reset Password">
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<TextField label="Email" type="email" />
				<TextField
					label="OTP"
					slotProps={{ htmlInput: { maxLength: 6 } }}
				/>
				<TextField label="New password" type="password" />
				<Button variant="contained">Reset password</Button>
			</Stack>
		</PageShell>
	);
}
