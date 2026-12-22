import { useState } from "react";
import { Alert, Box, Stack, Typography } from "@mui/material";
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

	return (
		<PageShell title="Profile">
			<Box sx={{ mt: 3 }}>
				<Stack spacing={2} sx={{ alignItems: "flex-start" }}>
					<Typography>Email: {user?.email ?? "Unavailable"}</Typography>
					<Typography>Account status: {user?.status ?? "Unavailable"}</Typography>
					<Typography>
						Email verified: {user?.emailVerified ? "Yes" : "No"}
					</Typography>
					{errorMessage && (
						<Alert severity="error" role="alert">
							{errorMessage}
						</Alert>
					)}
					<Button
						variant="outlined"
						loading={pendingAction === "logout"}
						disabled={pendingAction !== null}
						onClick={() => void handleLogout(false)}
					>
						Log out
					</Button>
					<Button
						variant="outlined"
						color="error"
						disabled={pendingAction !== null}
						onClick={() => setLogoutAllDialogOpen(true)}
					>
						Log out all sessions
					</Button>
				</Stack>
			</Box>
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
