import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import {
	Box,
	Card,
	CardContent,
	Chip,
	Stack,
	Typography,
} from "@mui/material";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import ShowChartOutlinedIcon from "@mui/icons-material/ShowChartOutlined";
import { usePortfolioQuery } from "../account/queries";
import { FeedbackState } from "../../components/ui/FeedbackState";
import { getAccountDataErrorMessage } from "../../lib/api/error";
import { DataTable } from "../../components/ui/DataTable";
import type { PortfolioPosition } from "../../lib/api/types";

export default function PortfolioPage() {
	const { externalId } = useParams();
	const query = usePortfolioQuery(externalId);

	if (!externalId) {
		return (
			<FeedbackState
				status="empty"
				message="Select an account to view its portfolio."
			/>
		);
	}

	if (query.isPending) {
		return <FeedbackState status="loading" message="Loading portfolio…" />;
	}

	if (query.isError) {
		return (
			<FeedbackState
				status="error"
				message={getAccountDataErrorMessage(query.error)}
				onRetry={() => void query.refetch()}
			/>
		);
	}

    const portfolio = query.data;

	return (
		<PageShell
			title="Portfolio"
			description="Review positions held in your simulated account."
			maxWidth={1100}
		>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 1100, mx: "auto" }}>
				<CardContent sx={{ p: { xs: 2, sm: 3 } }}>
					<Stack
						direction="row"
						spacing={1.5}
						sx={{
							alignItems: "center",
							justifyContent: "space-between",
						}}
					>
						<Stack direction="row" spacing={1.5} sx={{ alignItems: "center" }}>
							<Box
								sx={{
									display: "grid",
									placeItems: "center",
									width: 44,
									height: 44,
									borderRadius: 2,
									color: "primary.main",
									bgcolor: "action.hover",
								}}
							>
								<AccountBalanceWalletOutlinedIcon />
							</Box>
							<Box>
								<Typography variant="body2" color="text.secondary">
									Available balance
								</Typography>
								<Typography variant="h5" sx={{ mt: 0.25, fontWeight: 700 }}>
									{portfolio.availableBalance}{" "}
									<Typography
										component="span"
										variant="body1"
										color="text.secondary"
										sx={{ fontWeight: 500 }}
									>
										{portfolio.currency}
									</Typography>
								</Typography>
							</Box>
						</Stack>
						<Chip
							label={externalId}
							variant="outlined"
							size="small"
							sx={{ maxWidth: "45%", overflowWrap: "anywhere" }}
						/>
					</Stack>
				</CardContent>
			</Card>

			<Stack spacing={1.5} sx={{ mt: 4, maxWidth: 1100, mx: "auto" }}>
				<Stack direction="row" spacing={1} sx={{ alignItems: "center" }}>
					<ShowChartOutlinedIcon color="primary" />
					<Typography variant="h6" sx={{ fontWeight: 650 }}>
						Open positions
					</Typography>
				</Stack>
				{portfolio.positions.length === 0 ? (
					<FeedbackState
						status="empty"
						message="There are no open positions in this account."
					/>
				) : (
					<DataTable<PortfolioPosition>
						caption="Open portfolio positions"
						columns={[
							{ key: "symbol", header: "Symbol" },
							{ key: "exchange", header: "Exchange" },
							{ key: "quantity", header: "Quantity", align: "right" },
							{
								key: "averageCost",
								header: "Average cost",
								align: "right",
								render: (position) =>
									position.averageCost
										? `${position.averageCost} ${position.currency}`
										: "Unavailable",
							},
						]}
						rows={portfolio.positions}
						getRowKey={(position) =>
							`${position.exchange}:${position.instrumentId}`
						}
					/>
				)}
			</Stack>
		</PageShell>
	);
}
