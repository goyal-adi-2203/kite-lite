import { createTheme, type PaletteMode } from "@mui/material";

export function createAppTheme(mode: PaletteMode) {
	return createTheme({
		palette: {
			mode,
			background: mode === "light"
				? {
					default: "#f7f5f2",
					paper: "#fbfaf8",
				}
				: {
					default: "#181a1f",
					paper: "#202226",
				},
			text: mode === "light"
				? {
					primary: "#172033",
					secondary: "#667085",
				}
				: {
					primary: "#f3f4f6",
					secondary: "#aeb4bf",
				},
			divider: mode === "light" ? "#e5e0da" : "#34373d",
			primary: {
				main: mode === "light" ? "#387ed1" : "#75a7df",
			},
			success: {
				main: mode === "light" ? "#00897b" : "#35a79e",
			},
			error: {
				main: mode === "light" ? "#c94b50" : "#f87171",
			},
		},
		shape: {
			borderRadius: 10,
		},
	});
}
