import { IconButton, Switch } from "@mui/material";
import DarkModeOutlinedIcon from "@mui/icons-material/DarkModeOutlined";
import LightModeOutlinedIcon from "@mui/icons-material/LightModeOutlined";
import WbSunnyOutlinedIcon from "@mui/icons-material/WbSunnyOutlined";
import { useAppTheme } from "../../lib/theme/ThemeProvider";

export default function ThemeToggle() {
	const { mode, toggleTheme } = useAppTheme();

	return (
		<>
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
				{mode === "dark" ? <LightModeOutlinedIcon /> : <DarkModeOutlinedIcon />}
			</IconButton>
		</>
	);
}
