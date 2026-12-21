import PageShell from "../PageShell";
import { Stack } from "@mui/material";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";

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
