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
import CalendarMonthOutlinedIcon from "@mui/icons-material/CalendarMonthOutlined";
import PaymentsOutlinedIcon from "@mui/icons-material/PaymentsOutlined";
import type { ReactNode } from "react";
import { useAccountQuery } from "./queries";
import { FeedbackState } from "../../components/ui/FeedbackState";
import { getAccountDataErrorMessage } from "../../lib/api/error";

function AccountDetail({
	icon,
	label,
	value,
}: {
	icon: ReactNode;
	label: string;
	value: string;
}) {
	return (
		<Stack direction="row" spacing={1.5} sx={{ minWidth: 0 }}>
			<Box
				sx={{
					display: "grid",
					placeItems: "center",
					width: 40,
					height: 40,
					flexShrink: 0,
					borderRadius: 2,
					color: "primary.main",
					bgcolor: "action.hover",
				}}
			>
				{icon}
			</Box>
			<Box sx={{ minWidth: 0 }}>
				<Typography variant="body2" color="text.secondary">
					{label}
				</Typography>
				<Typography
					sx={{ mt: 0.25, fontWeight: 600, overflowWrap: "anywhere" }}
				>
					{value}
				</Typography>
			</Box>
		</Stack>
	);
}

export default function AccountPage() {
	const { externalId } = useParams();
	const query = useAccountQuery(externalId);

	if (!externalId) {
		return (
			<FeedbackState
				status="empty"
				message="Select an account to continue."
			/>
		);
	}

	if (query.isPending) {
		return <FeedbackState status="loading" message="Loading account…" />;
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

    const account = query.data;

	return (
		<PageShell
			title="Account"
			description="Your simulated trading account overview."
		>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 900 }}>
				<CardContent sx={{ p: { xs: 2, sm: 3 } }}>
					<Stack
						direction={{ xs: "column", sm: "row" }}
						spacing={2}
						sx={{
							justifyContent: "space-between",
							alignItems: { xs: "flex-start", sm: "center" },
						}}
					>
						<Stack
							direction="row"
							spacing={1.5}
							sx={{ alignItems: "center" }}
						>
							<AccountBalanceWalletOutlinedIcon color="primary" />
							<Box>
								<Typography variant="overline" color="text.secondary">
									ACCOUNT
								</Typography>
								<Typography variant="h6" sx={{ fontWeight: 650 }}>
									{account.externalId}
								</Typography>
							</Box>
						</Stack>
						<Chip
							label={account.status}
							color={account.status === "ACTIVE" ? "success" : "default"}
							variant="outlined"
							size="small"
						/>
					</Stack>
					<Box
						sx={{
							display: "grid",
							gridTemplateColumns: {
								xs: "1fr",
								sm: "repeat(2, minmax(0, 1fr))",
							},
							gap: { xs: 2.5, sm: 3 },
							mt: 3,
							pt: 3,
							borderTop: 1,
							borderColor: "divider",
						}}
					>
						<AccountDetail
							icon={<PaymentsOutlinedIcon fontSize="small" />}
							label="Available balance"
							value={`${account.availableBalance} ${account.currency}`}
						/>
						<AccountDetail
							icon={<CalendarMonthOutlinedIcon fontSize="small" />}
							label="Account created"
							value={account.createdAt}
						/>
					</Box>
				</CardContent>
			</Card>
		</PageShell>
	);
}
