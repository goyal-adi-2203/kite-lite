import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import AccountSelector from "../account/AccountSelector";
import { useState } from "react";
import { getNavigationItems } from "./navigation";
import { AccountIdProvider } from "../../lib/context/accountIdContext";
import { AppBar, IconButton, Toolbar, Box, Drawer, BottomNavigation, BottomNavigationAction } from "@mui/material";
import DarkModeOutlinedIcon from "@mui/icons-material/DarkModeOutlined";
import LightModeOutlinedIcon from "@mui/icons-material/LightModeOutlined";
import { useAppTheme } from "../../lib/theme/ThemeProvider";


export default function AppLayout() {
	const [selectedAccountId, setSelectedAccountId] = useState("1");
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
					<Box sx={{ flexGrow: 1, fontWeight: 700 }}>Kite Lite</Box>
					<Box sx={{ display: { xs: "none", md: "block" }, mr: 1 }}>
						<AccountSelector
							accountId={selectedAccountId}
							onChange={handleAccountChange}
						/>
					</Box>
					<IconButton color="inherit" onClick={toggleTheme} aria-label="Toggle color theme">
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
						width: 240,
						flexShrink: 0,
						"& .MuiDrawer-paper": {
							width: 240,
							position: "relative",
							borderRightColor: "divider",
						},
					}}
				>
					<nav className="space-y-1 p-3">
						{navigationItems.map((v) => {
							return (
								<NavLink
									key={v.path}
									to={v.path}
									end
									className={({ isActive }) =>
										isActive
											? "flex items-center rounded-md px-3 py-2"
											: "flex items-center rounded-md px-3 py-2"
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
									<span className="material-symbols-outlined mr-2 align-middle" aria-hidden="true">
										{v.icon}
									</span>
									<span>{v.label}</span>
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
