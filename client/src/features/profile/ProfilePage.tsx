import { useState } from "react";
import {
	Alert,
	Box,
	Card,
	CardContent,
	Chip,
	Divider,
	Stack,
	Typography,
} from "@mui/material";
import { Navigate, useNavigate, useParams } from "react-router-dom";
import DevicesOutlinedIcon from "@mui/icons-material/DevicesOutlined";
import LogoutOutlinedIcon from "@mui/icons-material/LogoutOutlined";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import CalendarMonthOutlinedIcon from "@mui/icons-material/CalendarMonthOutlined";
import PaymentsOutlinedIcon from "@mui/icons-material/PaymentsOutlined";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { Dialog } from "../../components/ui/Dialog";
import { FeedbackState } from "../../components/ui/FeedbackState";
import { getLogoutErrorMessage } from "../../lib/api/error";
import { useAuth } from "../../lib/auth/useAuth";
import { useSelectedAccountExternalId } from "../../lib/context/accountExternalIdContext";
import { useAccountQuery } from "../account/queries";
import { AccountDetail } from "../account/AccountDetail";

export default function ProfilePage() {
	const navigate = useNavigate();
	const { user, logout, logoutAll } = useAuth();
	const { userId: routeUserId } = useParams();
	const [pendingAction, setPendingAction] = useState<
		"logout" | "logout-all" | null
	>(null);
	const [logoutAllDialogOpen, setLogoutAllDialogOpen] = useState(false);
	const [errorMessage, setErrorMessage] = useState("");
	const selectedExternalId = useSelectedAccountExternalId();
	const accountQuery = useAccountQuery(selectedExternalId ?? undefined);

	function formatAccountCreated(value: string): string {
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return "Unavailable";
		return new Intl.DateTimeFormat(undefined, {
			day: "numeric",
			month: "short",
			year: "numeric",
		}).format(date);
	}

	async function handleLogout(allSessions: boolean) {
		setErrorMessage("");
		setPendingAction(allSessions ? "logout-all" : "logout");

		try {
			if (allSessions) {
				await logoutAll();
			} else {
				await logout();
			}
		} catch (error) {
			setErrorMessage(getLogoutErrorMessage(error));
		} finally {
			setPendingAction(null);
		}
	}

	if (
		user &&
		Number.isSafeInteger(user.id) &&
		user.id > 0 &&
		routeUserId !== String(user.id)
	) {
		return <Navigate to={`/profile/${user.id}`} replace />;
	}

	return (
		<PageShell
			title="Profile"
			description="Manage your account details and active sessions."
			maxWidth={760}
		>
			<Stack spacing={2.5} sx={{ mt: 3, maxWidth: 760, mx: "auto" }}>
				{user && !user.emailVerified && (
					<Alert
						severity="warning"
						icon={false}
						action={
							<Button
								onClick={() => navigate("/verify-email")}
								variant="outlined"
								color="warning"
								size="small"
							>
								Verify email
							</Button>
						}
						sx={{
							width: "100%",
							alignItems: "center",
							flexWrap: { xs: "wrap", sm: "nowrap" },
							"& .MuiAlert-message": {
								minWidth: 0,
							},
							"& .MuiAlert-action": {
								alignItems: "center",
								flexBasis: { xs: "100%", sm: "auto" },
								justifyContent: "flex-end",
								marginLeft: { xs: 0, sm: "auto" },
								marginRight: 0,
								padding: { xs: 0, sm: "4px 0 0 16px" },
							},
						}}
					>
						<Typography
							variant="subtitle2"
							sx={{ fontWeight: 650 }}
						>
							Verify your email
						</Typography>
						<Typography variant="body2">
							Confirm your address to complete account setup.
						</Typography>
					</Alert>
				)}
				<Card variant="outlined">
					<CardContent
						sx={{
							p: { xs: 2, sm: 3 },
							"&:last-child": { pb: { xs: 2, sm: 3 } },
						}}
					>
						<Stack
							direction={{ xs: "column", sm: "row" }}
							spacing={2}
							sx={{
								alignItems: { xs: "flex-start", sm: "center" },
							}}
						>
							<Box
								sx={{
									display: "grid",
									placeItems: "center",
									width: 48,
									height: 48,
									borderRadius: 2,
									color: "primary.main",
									bgcolor: "action.hover",
								}}
							>
								<AccountBalanceWalletOutlinedIcon />
							</Box>
							<Box sx={{ minWidth: 0, flex: 1 }}>
								<Typography
									variant="overline"
									color="text.secondary"
								>
									USER DETAILS
								</Typography>
								<Typography
									variant="h6"
									sx={{
										fontWeight: 650,
										overflowWrap: "anywhere",
									}}
								>
									{user?.email ?? "Email unavailable"}
								</Typography>
							</Box>
						</Stack>
						<Divider sx={{ my: 2.5 }} />
						<Box
							sx={{
								display: "grid",
								gridTemplateColumns: {
									xs: "1fr",
									sm: "1fr 1fr",
								},
								gap: 2,
							}}
						>
							<Box>
								<Typography
									variant="body2"
									color="text.secondary"
								>
									User Status
								</Typography>
								<Chip
									label={user?.status ?? "Unavailable"}
									color={
										user?.status === "ACTIVE"
											? "success"
											: "error"
									}
									variant="outlined"
									size="small"
									sx={{ mt: 0.75 }}
								/>
							</Box>
							<Box>
								<Typography
									variant="body2"
									color="text.secondary"
								>
									Email Verification
								</Typography>
								<Chip
									label={
										user?.emailVerified
											? "Verified"
											: "Not verified"
									}
									color={
										user?.emailVerified
											? "success"
											: "error"
									}
									variant="outlined"
									size="small"
									sx={{ mt: 0.75 }}
								/>
							</Box>
						</Box>
					</CardContent>
				</Card>

				<Card variant="outlined">
					<CardContent
						sx={{
							p: { xs: 2, sm: 3 },
							"&:last-child": { pb: { xs: 2, sm: 3 } },
						}}
					>
						<Stack
							direction={{ xs: "column", sm: "row" }}
							spacing={2}
							sx={{
								alignItems: { xs: "flex-start", sm: "center" },
								justifyContent: "space-between",
							}}
						>
							<Stack
								direction="row"
								spacing={1.5}
								sx={{ alignItems: "center" }}
							>
								<Box
									sx={{
										display: "grid",
										placeItems: "center",
										width: 48,
										height: 48,
										borderRadius: 2,
										color: "primary.main",
										bgcolor: "action.hover",
									}}
								>
									<AccountBalanceWalletOutlinedIcon />
								</Box>
								<Box sx={{ minWidth: 0 }}>
									<Typography variant="overline" color="text.secondary">
										SELECTED ACCOUNT
									</Typography>
									<Typography
										variant="h6"
										sx={{
											fontWeight: 650,
											overflowWrap: "anywhere",
										}}
									>
										{selectedExternalId ?? "No account selected"}
									</Typography>
								</Box>
							</Stack>

							{accountQuery.data && (
								<Chip
									label={accountQuery.data.status}
									color={
										accountQuery.data.status === "ACTIVE"
											? "success"
											: "error"
									}
									variant="outlined"
									size="small"
								/>
							)}
						</Stack>

						<Divider sx={{ my: 2.5 }} />

						{!selectedExternalId ? (
							<FeedbackState
								status="empty"
								message="Select an account from the profile menu."
							/>
						) : accountQuery.isPending ? (
							<FeedbackState
								status="loading"
								message="Loading account…"
							/>
						) : accountQuery.isError ? (
							<FeedbackState
								status="error"
								message="Could not load account details."
								onRetry={() => void accountQuery.refetch()}
							/>
						) : (
							<Box
								sx={{
									display: "grid",
									gridTemplateColumns: {
										xs: "1fr",
										sm: "1fr 1fr",
									},
									gap: 2,
								}}
							>
								<AccountDetail
									icon={<PaymentsOutlinedIcon fontSize="small" />}
									label="Available balance"
									value={`${accountQuery.data.availableBalance} ${accountQuery.data.currency}`}
								/>
								<AccountDetail
									icon={<CalendarMonthOutlinedIcon fontSize="small" />}
									label="Account created"
									value={formatAccountCreated(accountQuery.data.createdAt)}
								/>
							</Box>
						)}
					</CardContent>
				</Card>

				<Card variant="outlined">
					<CardContent
						sx={{
							p: { xs: 2, sm: 3 },
							"&:last-child": { pb: { xs: 2, sm: 3 } },
						}}
					>
						<Stack spacing={2}>
							<Box>
								<Typography
									variant="h6"
									sx={{ fontWeight: 650 }}
								>
									Session security
								</Typography>
								<Typography
									variant="body2"
									color="text.secondary"
									sx={{ mt: 0.5 }}
								>
									End this session or sign out on all devices.
								</Typography>
							</Box>
							{errorMessage && (
								<Alert severity="error" role="alert">
									{errorMessage}
								</Alert>
							)}
							<Stack
								direction={{ xs: "column", sm: "row" }}
								spacing={1.5}
							>
								<Button
									variant="outlined"
									startIcon={<LogoutOutlinedIcon />}
									loading={pendingAction === "logout"}
									disabled={pendingAction !== null}
									onClick={() => void handleLogout(false)}
									sx={{ flex: 1 }}
								>
									Log out
								</Button>
								<Button
									variant="outlined"
									color="error"
									startIcon={<DevicesOutlinedIcon />}
									disabled={pendingAction !== null}
									onClick={() => setLogoutAllDialogOpen(true)}
									sx={{ flex: 1 }}
								>
									Log out all sessions
								</Button>
							</Stack>
						</Stack>
					</CardContent>
				</Card>
			</Stack>
			<Dialog
				open={logoutAllDialogOpen}
				title="Log out all sessions?"
				onClose={() => setLogoutAllDialogOpen(false)}
			>
				<Stack spacing={2}>
					<Typography>
						This will end all active sessions for your account,
						including this one.
					</Typography>
					<Button
						color="error"
						startIcon={<DevicesOutlinedIcon />}
						loading={pendingAction === "logout-all"}
						disabled={pendingAction !== null}
						onClick={() => void handleLogout(true)}
					>
						Log out all sessions
					</Button>
				</Stack>
			</Dialog>
		</PageShell>
	);
}
