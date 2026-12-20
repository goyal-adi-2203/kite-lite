import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import AccountSelector from "../account/AccountSelector";
import { useState } from "react";
import { getNavigationItems } from "./navigation";
import { AccountIdProvider } from "../../lib/context/accountIdContext";
import { AppBar, IconButton, Toolbar, Box, Drawer, BottomNavigation, BottomNavigationAction, Switch } from "@mui/material";
import DarkModeOutlinedIcon from "@mui/icons-material/DarkModeOutlined";
import LightModeOutlinedIcon from "@mui/icons-material/LightModeOutlined";
import CloseIcon from "@mui/icons-material/Close";
import MenuIcon from "@mui/icons-material/Menu";
import WbSunnyOutlinedIcon from "@mui/icons-material/WbSunnyOutlined";
import { useAppTheme } from "../../lib/theme/ThemeProvider";


export default function AppLayout() {
	const [selectedAccountId, setSelectedAccountId] = useState("1");
	const [sidebarExpanded, setSidebarExpanded] = useState(true);
	const navigationItems = getNavigationItems(selectedAccountId);
	const navigate = useNavigate();
	const location = useLocation();
	const { mode, toggleTheme } = useAppTheme();

	function handleAccountChange(accountId: string) {
		setSelectedAccountId(accountId);
		if (location.pathname.includes("/accounts/")) {
			const sections = location.pathname.split("/");
			sections[2] = accountId;
			navigate(sections.join("/"));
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
						sx={{ display: { xs: "none", md: "inline-flex" }, mr: 1 }}
						color="inherit"
						onClick={() => setSidebarExpanded((expanded) => !expanded)}
						aria-label={sidebarExpanded ? "Collapse sidebar" : "Expand sidebar"}
						aria-expanded={sidebarExpanded}
					>
						<Box sx={{ display: "grid", placeItems: "center" }}>
							<MenuIcon
								aria-hidden="true"
								sx={{
									gridArea: "1 / 1",
									opacity: sidebarExpanded ? 0 : 1,
									transform: sidebarExpanded ? "rotate(-90deg) scale(0.7)" : "none",
									transition: "opacity 180ms ease, transform 180ms ease",
								}}
							/>
							<CloseIcon
								aria-hidden="true"
								sx={{
									gridArea: "1 / 1",
									opacity: sidebarExpanded ? 1 : 0,
									transform: sidebarExpanded ? "none" : "rotate(90deg) scale(0.7)",
									transition: "opacity 180ms ease, transform 180ms ease",
								}}
							/>
						</Box>
					</IconButton>
					<Box sx={{ flexGrow: 1, display: "flex", alignItems: "center", gap: 1, fontWeight: 700 }}>
						<Box
							component="img"
							src="/kite-lite-mark.svg"
							alt=""
							sx={{ width: 32, height: 32 }}
						/>
						<span>Kite Lite</span>
					</Box>
					<Box sx={{ display: { xs: "none", md: "block" }, mr: 1 }}>
						<AccountSelector
							accountId={selectedAccountId}
							onChange={handleAccountChange}
						/>
					</Box>
					<Switch
						checked={mode === "dark"}
						onChange={toggleTheme}
						slotProps={{ input: { "aria-label": "Enable dark mode" } }}
						icon={
							<WbSunnyOutlinedIcon
								sx={{
									fontSize: 18,
									color: "#a86400",
									width: 22,
									height: 22,
									padding: "3px",
									boxSizing: "border-box",
									borderRadius: "50%",
									backgroundColor: "#fff",
									border: "1px solid #c9c3bc",
									boxShadow: "0 1px 4px rgba(16, 24, 40, 0.3)",
								}}
							/>
						}
						checkedIcon={
							<DarkModeOutlinedIcon
								sx={{
									fontSize: 18,
									color: "#fff",
									width: 22,
									height: 22,
									padding: "3px",
									boxSizing: "border-box",
									borderRadius: "50%",
									backgroundColor: "#344054",
									border: "1px solid #8792a2",
									boxShadow: "0 1px 4px rgba(16, 24, 40, 0.3)",
								}}
							/>
						}
						sx={{
							display: { xs: "none", md: "inline-flex" },
							width: 58,
							height: 36,
							padding: "3px",
							"& .MuiSwitch-switchBase": {
								padding: "7px",
								"&.Mui-checked": {
									transform: "translateX(22px)",
									"& + .MuiSwitch-track": {
										opacity: 1,
										backgroundColor: mode === "dark" ? "#667085" : "#dedbd6",
									},
								},
							},
							"& .MuiSwitch-track": {
								height: 30,
								boxSizing: "border-box",
								borderRadius: 999,
								opacity: 1,
								backgroundColor: mode === "dark" ? "#505866" : "#dedbd6",
								border: mode === "dark" ? "1px solid #667085" : "1px solid #c9c3bc",
							},
							"& .MuiSwitch-switchBase.Mui-checked + .MuiSwitch-track": {
								opacity: 1,
								backgroundColor: mode === "dark" ? "#505866" : "#dedbd6",
							},
						}}
					/>
					<IconButton
						sx={{ display: { xs: "inline-flex", md: "none" } }}
						color="inherit"
						onClick={toggleTheme}
						aria-label="Toggle color theme"
					>
						{mode === "dark"
							? <LightModeOutlinedIcon />
							: <DarkModeOutlinedIcon />}
					</IconButton>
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
					<nav className={sidebarExpanded ? "space-y-1 p-3" : "space-y-1 p-2"}>
						{navigationItems.map((v) => {
							return (
								<NavLink
									key={v.path}
									to={v.path}
									end
									aria-label={v.label}
									title={sidebarExpanded ? undefined : v.label}
									className={sidebarExpanded
										? "flex items-center rounded-md px-3 py-2"
										: "flex items-center justify-center rounded-md px-0 py-2"}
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
					<AccountIdProvider accountId={selectedAccountId}>
						<Outlet />
					</AccountIdProvider>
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
				{navigationItems.map((item) => (
					<BottomNavigationAction
						key={item.path}
						label={item.label}
						icon={
							<span className="material-symbols-outlined" aria-hidden="true">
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
