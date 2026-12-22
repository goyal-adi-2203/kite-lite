import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import { Card, CardContent, Chip, Stack, Typography } from "@mui/material";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";

export default function AccountPage() {
	const { accountId } = useParams();
	return (
		<PageShell
			title="Account"
			description="Your simulated trading account overview."
		>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 760 }}>
				<CardContent sx={{ p: { xs: 2, sm: 3 } }}>
					<Stack spacing={2}>
						<Stack
							direction="row"
							spacing={1.5}
							sx={{ alignItems: "center" }}
						>
							<AccountBalanceWalletOutlinedIcon color="primary" />
							<Typography variant="h6" sx={{ fontWeight: 650 }}>
								Account overview
							</Typography>
						</Stack>
						<Typography color="text.secondary">
							Account summary and balance will appear here when account data is connected.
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
