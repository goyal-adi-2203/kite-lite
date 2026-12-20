import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import { Box, Typography } from "@mui/material";

export default function AccountPage() {
	const { accountId } = useParams();
	return (
		<PageShell title="Account">
			<Box sx={{ mt: 3 }}>
				<Typography>Account ID: {accountId}</Typography>
				<Typography>Account summary and balance will appear here.</Typography>
			</Box>
		</PageShell>
	);
}
