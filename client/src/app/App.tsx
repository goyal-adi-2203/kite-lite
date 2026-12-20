// import { useState } from "react";
import { BrowserRouter } from 'react-router-dom'
import { AppThemeProvider } from '../lib/theme/ThemeProvider'
import "./App.css";
import AppRoutes from "./routes/routes";

function App() {

	return (
		<AppThemeProvider>
			<BrowserRouter>
				<AppRoutes />
			</BrowserRouter>
		</AppThemeProvider>
	);
}

export default App;
