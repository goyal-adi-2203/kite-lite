import {
	NavLink,
	Outlet,
	useLocation,
	useMatch,
	useNavigate,
} from "react-router-dom";
import AccountSelector from "../account/AccountSelector";
import { useState } from "react";
import { getNavigationItems } from "./navigation";
import { AccountExternalIdProvider } from "../../lib/context/accountExternalIdContext";
import {
	AppBar,
	IconButton,
	Toolbar,
	Box,
	Drawer,
	BottomNavigation,
	BottomNavigationAction,
} from "@mui/material";
import CloseIcon from "@mui/icons-material/Close";
import MenuIcon from "@mui/icons-material/Menu";
import ThemeToggle from "../ui/ThemeToggle";
import { useAccountsQuery } from "../../features/account/queries";
import { useAuth } from "../../lib/auth/useAuth";

export default function AppLayout() {
	const accountsQuery = useAccountsQuery();
	const { user } = useAuth();
	const accountRoute = useMatch("/accounts/:externalId/*");
	const [rememberedExternalId, setRememberedExternalId] = useState<
		string | null
	>(null);

	const [sidebarExpanded, setSidebarExpanded] = useState(true);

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

	function handleAccountChange(nextExternalId: string) {
		setRememberedExternalId(nextExternalId);

		if (accountRoute) {
			const segments = location.pathname.split("/");
			segments[2] = nextExternalId;
			navigate(segments.join("/"), { replace: true });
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
					<IconButton
						sx={{
							display: { xs: "none", md: "inline-flex" },
							mr: 1,
						}}
						color="inherit"
						onClick={() =>
							setSidebarExpanded((expanded) => !expanded)
						}
						aria-label={
							sidebarExpanded
								? "Collapse sidebar"
								: "Expand sidebar"
						}
						aria-expanded={sidebarExpanded}
					>
						<Box sx={{ display: "grid", placeItems: "center" }}>
							<MenuIcon
								aria-hidden="true"
								sx={{
									gridArea: "1 / 1",
									opacity: sidebarExpanded ? 0 : 1,
									transform: sidebarExpanded
										? "rotate(-90deg) scale(0.7)"
										: "none",
									transition:
										"opacity 180ms ease, transform 180ms ease",
								}}
							/>
							<CloseIcon
								aria-hidden="true"
								sx={{
									gridArea: "1 / 1",
									opacity: sidebarExpanded ? 1 : 0,
									transform: sidebarExpanded
										? "none"
										: "rotate(90deg) scale(0.7)",
									transition:
										"opacity 180ms ease, transform 180ms ease",
								}}
							/>
						</Box>
					</IconButton>
					<Box
						sx={{
							flexGrow: 1,
							minWidth: 0,
							display: "flex",
							alignItems: "center",
							gap: 1,
							fontWeight: 700,
						}}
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
						sx={{
							display: { xs: "block", md: "none" },
							width: { xs: 136, sm: 180 },
							flexShrink: 0,
							mr: 1,
						}}
					>
						<AccountSelector
							accounts={accounts}
							externalId={selectedExternalId}
							loading={accountsQuery.isPending}
							error={accountsQuery.error}
							onRetry={() => void accountsQuery.refetch()}
							onChange={handleAccountChange}
						/>
					</Box>
					<Box sx={{ display: { xs: "none", md: "block" }, mr: 1 }}>
						<AccountSelector
							accounts={accounts}
							externalId={selectedExternalId}
							loading={accountsQuery.isPending}
							error={accountsQuery.error}
							onRetry={() => void accountsQuery.refetch()}
							onChange={handleAccountChange}
						/>
					</Box>
					<ThemeToggle />
				</Toolbar>
			</AppBar>

			<div className="md:flex md:min-h-[calc(100vh-57px)]">
				<Drawer
					variant="permanent"
					sx={{
						display: { xs: "none", md: "block" },
						width: sidebarExpanded ? 240 : 72,
						flexShrink: 0,
						overflow: "hidden",
						transition: "width 220ms ease",
						"& .MuiDrawer-paper": {
							width: sidebarExpanded ? 240 : 72,
							position: "relative",
							overflowX: "hidden",
							borderRightColor: "divider",
							transition: "width 220ms ease",
						},
					}}
				>
					<nav
						className={
							sidebarExpanded ? "space-y-1 p-3" : "space-y-1 p-2"
						}
					>
						{navigationItems?.map((v) => {
							return (
								<NavLink
									key={v.path}
									to={v.path}
									end
									aria-label={v.label}
									title={
										sidebarExpanded ? undefined : v.label
									}
									className={
										sidebarExpanded
											? "flex items-center rounded-md px-3 py-2"
											: "flex items-center justify-center rounded-md px-0 py-2"
									}
									style={({ isActive }) => ({
										backgroundColor: isActive
											? "var(--mui-palette-action-selected)"
											: "transparent",
										color: isActive
											? "var(--mui-palette-primary-main)"
											: "inherit",
										textDecoration: "none",
										fontWeight: isActive ? 600 : 400,
									})}
								>
									<span
										className={`material-symbols-outlined align-middle${sidebarExpanded ? " mr-2" : ""}`}
										aria-hidden="true"
									>
										{v.icon}
									</span>
									{sidebarExpanded && <span>{v.label}</span>}
								</NavLink>
							);
						})}
					</nav>
				</Drawer>

				<main className="min-w-0 flex-1 pb-16 md:pb-0">
					<AccountExternalIdProvider externalId={selectedExternalId}>
						<Outlet />
					</AccountExternalIdProvider>
				</main>
			</div>

			<BottomNavigation
				showLabels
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
		</div>
	);
}
