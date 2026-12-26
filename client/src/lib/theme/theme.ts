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
		components: {
			MuiButton: {
				defaultProps: {
					disableElevation: true,
				},
				styleOverrides: {
					root: {
						borderRadius: 8,
						fontWeight: 600,
						minHeight: 44,
						textTransform: "none",
					},
				},
			},
			MuiIconButton: {
				styleOverrides: {
					root: {
						minWidth: 44,
						minHeight: 44,
					},
				},
			},
			MuiSelect: {
				styleOverrides: {
					select: {
						boxSizing: "border-box",
						display: "flex",
						alignItems: "center",
						minHeight: 44,
					},
				},
			},
			MuiTextField: {
				defaultProps: {
					fullWidth: true,
					variant: "outlined",
				},
			},
			MuiOutlinedInput: {
				styleOverrides: {
					root: {
						borderRadius: 8,
					},
				},
			},
			MuiPaper: {
				styleOverrides: {
					root: {
						backgroundImage: "none",
					},
				},
			},
			MuiDialog: {
				styleOverrides: {
					paper: {
						border: `1px solid ${mode === "light" ? "#e5e0da" : "#34373d"}`,
						borderRadius: 12,
					},
				},
			},
			MuiTableCell: {
				styleOverrides: {
					root: {
						borderBottomColor: mode === "light" ? "#e5e0da" : "#34373d",
					},
					head: {
						backgroundColor: mode === "light" ? "#f0ece6" : "#25282e",
						fontWeight: 600,
					},
				},
			},
			MuiAlert: {
				styleOverrides: {
					root: {
						borderRadius: 10,
					},
				},
			},
		},
	});
}
