import PageShell from "../PageShell";
import { Card, CardContent, Stack, Typography } from "@mui/material";
import InsightsOutlinedIcon from "@mui/icons-material/InsightsOutlined";

export default function DashboardPage() {
	return (
		<PageShell
			title="Dashboard"
			description="A clear view of your practice portfolio and market activity."
			maxWidth={900}
		>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 900, mx: "auto" }}>
				<CardContent sx={{ p: { xs: 2, sm: 3 } }}>
					<Stack spacing={1.5} sx={{ alignItems: "flex-start" }}>
						<InsightsOutlinedIcon color="primary" />
						<Typography variant="h6" sx={{ fontWeight: 650 }}>
							Your market overview
						</Typography>
						<Typography color="text.secondary">
							Portfolio balances and market activity will appear here when the
							account and market data are connected.
						</Typography>
					</Stack>
				</CardContent>
			</Card>
		</PageShell>
	);
}
