import {
	NavLink,
	Outlet,
	useLocation,
	useMatch,
	useNavigate,
} from "react-router-dom";
import { useState } from "react";
import { getNavigationItems } from "./navigation";
import { AccountExternalIdProvider } from "../../lib/context/accountExternalIdContext";
import {
	AppBar,
	IconButton,
	Toolbar,
	Box,
	BottomNavigation,
	BottomNavigationAction,
	Alert,
	CircularProgress,
	Menu,
	MenuItem,
	Divider,
	ListSubheader,
	Avatar,
	Typography,
	Snackbar,
} from "@mui/material";
import { alpha, useTheme } from "@mui/material/styles";
import LogoutOutlinedIcon from "@mui/icons-material/LogoutOutlined";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import PersonOutlineOutlinedIcon from "@mui/icons-material/PersonOutlineOutlined";
import CheckCircleOutlinedIcon from "@mui/icons-material/CheckCircleOutlined";
import ThemeToggle from "../ui/ThemeToggle";
import { useAccountsQuery } from "../../features/account/queries";
import { useAuth } from "../../lib/auth/useAuth";
import { getLogoutErrorMessage } from "../../lib/api/error";

export default function AppLayout() {
	const theme = useTheme();
	const accountsQuery = useAccountsQuery();
	const { user, logout } = useAuth();
	const accountRoute = useMatch("/accounts/:externalId/*");
	const [rememberedExternalId, setRememberedExternalId] = useState<
		string | null
	>(null);

	const [logoutPending, setLogoutPending] = useState(false);
	const [logoutError, setLogoutError] = useState("");
	const [profileMenuAnchor, setProfileMenuAnchor] =
		useState<HTMLElement | null>(null);

	const accounts = accountsQuery.data ?? [];
	const routeExternalId = accountRoute?.params.externalId ?? null;
	const rememberedAccount = accounts.find(
		(account) => account.externalId === rememberedExternalId,
	);

	const selectedExternalId =
		routeExternalId ??
		(rememberedAccount ? rememberedAccount.externalId : null) ??
		(accounts[0]?.externalId ?? null);
	const navigationItems = getNavigationItems(selectedExternalId, user?.id ?? null);

	const navigate = useNavigate();
	const location = useLocation();
	const activeNavigationPath = navigationItems.find(
		(item) => item.path === location.pathname,
	)?.path;

	function handleAccountChange(nextExternalId: string) {
		setRememberedExternalId(nextExternalId);

		if (accountRoute) {
			const segments = location.pathname.split("/");
			segments[2] = nextExternalId;
			navigate(segments.join("/"), { replace: true });
		}
	}

	async function handleLogout() {
		setLogoutError("");
		setLogoutPending(true);

		try {
			await logout();
		} catch (error) {
			setLogoutError(getLogoutErrorMessage(error));
		} finally {
			setLogoutPending(false);
		}
	}

	return (
		<div className="min-h-screen">
			<AppBar
				position="sticky"
				elevation={0}
				color="inherit"
				sx={{
					bgcolor: "background.paper",
					color: "text.primary",
					borderBottom: 1,
					borderColor: "divider",
				}}
			>
				<Toolbar>
					<Box
						component={NavLink}
						to="/dashboard"
						sx={{
							flexGrow: { xs: 1, md: 0 },
							minWidth: 0,
							display: "flex",
							alignItems: "center",
							gap: 1,
							fontWeight: 700,
							mr: { xs: 0, md: 2 },
							color: "inherit",
							textDecoration: "none",
						}}
						aria-label="Go to Dashboard"
					>
						<Box
							component="img"
							src="/kite-lite-mark.svg"
							alt=""
							sx={{ width: 32, height: 32 }}
						/>
						<span>Kite Lite</span>
					</Box>
					<Box
						component="nav"
						aria-label="Primary navigation"
						sx={{
							display: { xs: "none", md: "flex" },
							flexGrow: 1,
							alignItems: "center",
							gap: 0.5,
							minWidth: 0,
						}}
					>
						{navigationItems.map((item) => (
							<NavLink
								key={item.path}
								to={item.path}
								end
								style={({ isActive }) => ({
									display: "flex",
									alignItems: "center",
									minHeight: 40,
									padding: "8px 10px",
									borderRadius: 8,
									textDecoration: "none",
									color: isActive
										? theme.palette.primary.main
										: "inherit",
									backgroundColor: isActive
										? alpha(theme.palette.primary.main, 0.16)
										: "transparent",
									fontWeight: isActive ? 700 : 500,
									whiteSpace: "nowrap",
								})}
							>
								<span
									className="material-symbols-outlined align-middle mr-1"
									aria-hidden="true"
									style={{ fontSize: 20 }}
								>
									{item.icon}
								</span>
								<span>{item.label}</span>
							</NavLink>
						))}
					</Box>
					<Box
						sx={{
							display: "flex",
							alignItems: "center",
							gap: 0.5,
						}}
					>
						<ThemeToggle />
						<IconButton
							aria-label="Open profile and account menu"
							aria-controls={
								profileMenuAnchor ? "profile-account-menu" : undefined
							}
							aria-haspopup="menu"
							aria-expanded={
								profileMenuAnchor ? "true" : undefined
							}
							onClick={(event) =>
								setProfileMenuAnchor(event.currentTarget)
							}
							color="inherit"
						>
							<Avatar
								sx={{
									width: 32,
									height: 32,
									bgcolor: "primary.main",
									fontSize: 14,
								}}
							>
								{user?.email?.charAt(0).toUpperCase() ?? "U"}
							</Avatar>
						</IconButton>
					</Box>
				</Toolbar>
			</AppBar>

			<Menu
				id="profile-account-menu"
				anchorEl={profileMenuAnchor}
				open={Boolean(profileMenuAnchor)}
				onClose={() => setProfileMenuAnchor(null)}
				anchorOrigin={{ vertical: "bottom", horizontal: "right" }}
				transformOrigin={{ vertical: "top", horizontal: "right" }}
				slotProps={{
					paper: {
						sx: {
							width: 280,
							mt: 1,
						},
					},
				}}
			>
				<Box sx={{ px: 2, py: 1.25 }}>
					<Typography variant="subtitle2" sx={{ fontWeight: 700 }}>
						{user?.email ?? "Account"}
					</Typography>
					<Typography variant="caption" color="text.secondary">
						Selected: {selectedExternalId ?? "No account"}
					</Typography>
				</Box>

				<Divider />

				<MenuItem
					onClick={() => {
						setProfileMenuAnchor(null);
						navigate(
							user?.id === null || user?.id === undefined
								? "/profile"
								: `/profile/${user.id}`,
						);
					}}
				>
					<PersonOutlineOutlinedIcon fontSize="small" sx={{ mr: 1.5 }} />
					Profile
				</MenuItem>

				<ListSubheader sx={{ lineHeight: "32px" }}>
					Accounts
				</ListSubheader>

				{accountsQuery.isPending && (
					<MenuItem disabled>
						<CircularProgress size={16} sx={{ mr: 1.5 }} />
						Loading accounts
					</MenuItem>
				)}

				{accountsQuery.isError && (
					<MenuItem
						onClick={() => {
							void accountsQuery.refetch();
						}}
					>
						Couldn’t load accounts — retry
					</MenuItem>
				)}

				{accounts.map((account) => {
					const isSelected = account.externalId === selectedExternalId;
					return (
						<MenuItem
							key={account.externalId}
							selected={isSelected}
							onClick={() => {
								setProfileMenuAnchor(null);
								handleAccountChange(account.externalId);
							}}
						>
							<AccountBalanceWalletOutlinedIcon
								fontSize="small"
								sx={{ mr: 1.5 }}
							/>
							<Typography
								variant="body2"
								sx={{ flexGrow: 1, overflowWrap: "anywhere" }}
							>
								{account.externalId}
							</Typography>
							{isSelected && (
								<CheckCircleOutlinedIcon
									fontSize="small"
									color="success"
								/>
							)}
						</MenuItem>
					);
				})}

				<Divider />

				<MenuItem
					disabled={logoutPending}
					onClick={() => {
						setProfileMenuAnchor(null);
						void handleLogout();
					}}
				>
					<LogoutOutlinedIcon
						fontSize="small"
						color="error"
						sx={{ mr: 1.5 }}
					/>
					<Typography variant="body2" color="error">
						{logoutPending ? "Logging out…" : "Log out"}
					</Typography>
				</MenuItem>
			</Menu>

			<main className="h-[calc(100vh-57px)] min-w-0 overflow-y-auto pb-16 md:pb-0">
				<AccountExternalIdProvider externalId={selectedExternalId}>
					<Outlet />
				</AccountExternalIdProvider>
			</main>

			<BottomNavigation
				showLabels
				value={activeNavigationPath ?? null}
				sx={{
					display: { xs: "flex", md: "none" },
					position: "fixed",
					bottom: 0,
					left: 0,
					right: 0,
					borderTop: 1,
					borderColor: "divider",
					zIndex: 1200,
				}}
			>
				{navigationItems?.map((item) => (
					<BottomNavigationAction
						key={item.path}
						label={item.label}
						value={item.path}
						icon={
							<span
								className="material-symbols-outlined"
								aria-hidden="true"
							>
								{item.icon}
							</span>
						}
						onClick={() => navigate(item.path)}
					/>
				))}
			</BottomNavigation>
			<Snackbar
				open={Boolean(logoutError)}
				autoHideDuration={6000}
				onClose={() => setLogoutError("")}
				anchorOrigin={{ vertical: "bottom", horizontal: "right" }}
			>
				<Alert
					severity="error"
					onClose={() => setLogoutError("")}
					role="alert"
				>
					{logoutError}
				</Alert>
			</Snackbar>
		</div>
	);
}
