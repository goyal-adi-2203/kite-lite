import PageShell from "../PageShell";
import { Stack } from "@mui/material";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";

export default function ResetPasswordPage() {
	return (
		<PageShell
			title="Reset password"
			description="Use the code sent to your email to choose a new password."
		>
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
