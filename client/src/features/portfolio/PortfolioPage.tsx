import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import { Box, Typography } from "@mui/material";

export default function PortfolioPage() {
	const { accountId } = useParams();
	return (
		<PageShell title="Portfolio">
			<Box sx={{ mt: 3 }}>
				<Typography>Account ID: {accountId}</Typography>
				<Typography>No positions</Typography>
			</Box>
		</PageShell>
	);
}
