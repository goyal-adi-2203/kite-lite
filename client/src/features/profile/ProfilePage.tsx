import PageShell from "../PageShell";
import { Box, Typography } from "@mui/material";

export default function ProfilePage() {
	return (
		<PageShell title="Profile">
			<Box sx={{ mt: 3 }}>
				<Typography>Email placeholder</Typography>
				<Typography>Account status placeholder</Typography>
				<Typography>Email verification status placeholder</Typography>
			</Box>
		</PageShell>
	);
}
