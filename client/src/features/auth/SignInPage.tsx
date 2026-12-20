import PageShell from "../PageShell";
import { Button, Stack, TextField } from "@mui/material";

export default function SignInPage() {
	return (
		<PageShell title="Sign In">
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<TextField label="Email" type="email" />
				<TextField label="Password" type="password" />
				<Button variant="contained">Sign In</Button>
				<Button variant="text">Forgot password</Button>
				<Button variant="text">Create account</Button>
			</Stack>
		</PageShell>
	);
}
