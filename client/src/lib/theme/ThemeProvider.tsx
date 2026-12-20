/* eslint-disable react-refresh/only-export-components */
import { CssBaseline, ThemeProvider as MuiThemeProvider } from "@mui/material";
import type { PaletteMode } from "@mui/material";
import {
	createContext,
	type ChangeEvent,
	type MouseEvent,
	type ReactNode,
	useContext,
	useMemo,
	useState,
} from "react";
import { createAppTheme } from "./theme";

type ThemeContextValue = {
	mode: PaletteMode;
	toggleTheme: (
		event: MouseEvent<HTMLElement> | ChangeEvent<HTMLInputElement>,
	) => void;
};

const ThemeContext = createContext<ThemeContextValue | null>(null);

function initialMode(): PaletteMode {
	const stored = localStorage.getItem("kite-lite-theme");
	if (stored === "light" || stored === "dark") {
		return stored;
	}
	return window.matchMedia("(prefers-color-scheme: dark)").matches
		? "dark"
		: "light";
}

export function AppThemeProvider({ children }: { children: ReactNode }) {
	const [mode, setMode] = useState<PaletteMode>(initialMode);

	const toggleTheme = (
		event: MouseEvent<HTMLElement> | ChangeEvent<HTMLInputElement>,
	) => {
		const nextMode: PaletteMode = mode === "light" ? "dark" : "light";

		const applyMode = () => {
			setMode(nextMode);
			localStorage.setItem("kite-lite-theme", nextMode);
		};

		const documentWithView = document as Document & {
			startViewTransition?: (callback: () => void) => {
				skipped: boolean;
				finished: Promise<void>;
			};
		};

		if (!documentWithView.startViewTransition) {
			applyMode();
			return;
		}

		const rect = event.currentTarget.getBoundingClientRect();
		const x = rect.left + rect.width / 2;
		const y = rect.top + rect.height / 2;
		const endRadius = Math.hypot(
			Math.max(x, window.innerWidth - x),
			Math.max(y, window.innerHeight - y),
		);

		document.documentElement.style.setProperty("--theme-x", `${x}px`);
		document.documentElement.style.setProperty("--theme-y", `${y}px`);
		document.documentElement.style.setProperty("--theme-radius", `${endRadius}px`);

		documentWithView.startViewTransition(applyMode);
	};

	const theme = useMemo(() => createAppTheme(mode), [mode]);

	return (
		<ThemeContext.Provider value={{ mode, toggleTheme }}>
			<MuiThemeProvider theme={theme}>
				<CssBaseline />
				{children}
			</MuiThemeProvider>
		</ThemeContext.Provider>
	);
}

export function useAppTheme() {
	const value = useContext(ThemeContext);
	if (!value) {
		throw new Error("useAppTheme must be used inside AppThemeProvider");
	}
	return value;
}
