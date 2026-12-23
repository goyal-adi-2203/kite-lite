import { useState } from "react";
import {
	Alert,
	Box,
	Card,
	CardContent,
	Divider,
	Stack,
	Typography,
} from "@mui/material";
import { Navigate, useParams } from "react-router-dom";
import DevicesOutlinedIcon from "@mui/icons-material/DevicesOutlined";
import LogoutOutlinedIcon from "@mui/icons-material/LogoutOutlined";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { Dialog } from "../../components/ui/Dialog";
import { ApiError } from "../../lib/api/client";
import { useAuth } from "../../lib/auth/useAuth";

function getLogoutErrorMessage(error: unknown): string {
	if (error instanceof ApiError && error.status === 401) {
		return "Your session could not be verified. Try signing in again.";
	}

	if (error instanceof ApiError && error.status >= 500) {
		return "The service couldn't end your session. Try again shortly.";
	}

	return "Couldn't end your session. Check your connection and try again.";
}

export default function ProfilePage() {
	const { user, logout, logoutAll } = useAuth();
	const { userId: routeUserId } = useParams();
	const [pendingAction, setPendingAction] = useState<
		"logout" | "logout-all" | null
	>(null);
	const [logoutAllDialogOpen, setLogoutAllDialogOpen] = useState(false);
	const [errorMessage, setErrorMessage] = useState("");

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
		>
			<Stack spacing={2.5} sx={{ mt: 3, maxWidth: 760 }}>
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
							sx={{ alignItems: { xs: "flex-start", sm: "center" } }}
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
								<Typography variant="overline" color="text.secondary">
									USER DETAILS
								</Typography>
								<Typography
									variant="h6"
									sx={{ fontWeight: 650, overflowWrap: "anywhere" }}
								>
									{user?.email ?? "Email unavailable"}
								</Typography>
							</Box>
						</Stack>
						<Divider sx={{ my: 2.5 }} />
						<Box
							sx={{
								display: "grid",
								gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" },
								gap: 2,
							}}
						>
							<Box>
								<Typography variant="body2" color="text.secondary">
									User Status
								</Typography>
								<Typography sx={{ mt: 0.5, fontWeight: 600 }}>
									{user?.status ?? "Unavailable"}
								</Typography>
							</Box>
							<Box>
								<Typography variant="body2" color="text.secondary">
									Email Verification
								</Typography>
								<Typography sx={{ mt: 0.5, fontWeight: 600 }}>
									{user?.emailVerified ? "Verified" : "Not verified"}
								</Typography>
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
						<Stack spacing={2}>
							<Box>
								<Typography variant="h6" sx={{ fontWeight: 650 }}>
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
							<Stack direction={{ xs: "column", sm: "row" }} spacing={1.5}>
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
						This will end all active sessions for your account, including
						this one.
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
