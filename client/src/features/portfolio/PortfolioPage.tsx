import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import { Card, CardContent, Chip, Stack, Typography } from "@mui/material";
import ShowChartOutlinedIcon from "@mui/icons-material/ShowChartOutlined";

export default function PortfolioPage() {
	const { accountId } = useParams();
	return (
		<PageShell
			title="Portfolio"
			description="Review positions held in your simulated account."
		>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 760 }}>
				<CardContent sx={{ p: { xs: 2, sm: 3 } }}>
					<Stack spacing={2}>
						<Stack
							direction="row"
							spacing={1.5}
							sx={{ alignItems: "center" }}
						>
							<ShowChartOutlinedIcon color="primary" />
							<Typography variant="h6" sx={{ fontWeight: 650 }}>
								Positions
							</Typography>
						</Stack>
						<Typography color="text.secondary">
							Positions will appear here when portfolio data is connected.
						</Typography>
						{accountId && (
							<Chip
								label={`Account ID: ${accountId}`}
								variant="outlined"
								sx={{ alignSelf: "flex-start", maxWidth: "100%" }}
							/>
						)}
					</Stack>
				</CardContent>
			</Card>
		</PageShell>
	);
}
