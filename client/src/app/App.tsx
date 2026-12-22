// import { useState } from "react";
import { BrowserRouter } from "react-router-dom";
import { AppThemeProvider } from "../lib/theme/ThemeProvider";
import "./App.css";
import AppRoutes from "./routes/routes";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import AuthProvider from "../lib/auth/AuthProvider";

const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			retry: false,
		},
	},
});

function App() {
	return (
		<StrictMode>
			<AppThemeProvider>
				<QueryClientProvider client={queryClient}>
					<BrowserRouter>
						<AuthProvider>
							<AppRoutes />
						</AuthProvider>
					</BrowserRouter>
				</QueryClientProvider>
			</AppThemeProvider>
		</StrictMode>
	);
}

export default App;
