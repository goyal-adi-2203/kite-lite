import PageShell from "../PageShell";
import { Button, Stack, TextField } from "@mui/material";

export default function SignUpPage() {
	return (
		<PageShell title="Sign Up">
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<TextField label="Email" type="email" />
				<TextField label="Password" type="password" />
				<TextField label="Confirm password" type="password" />
				<Button variant="contained">Create account</Button>
			</Stack>
		</PageShell>
	);
}
