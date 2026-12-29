import { Navigate, Route, Routes } from "react-router-dom";
import AuthLayout from "../../components/layout/AuthLayout";
import AppLayout from "../../components/layout/AppLayout";
import SignInPage from "../../features/auth/SignInPage";
import SignUpPage from "../../features/auth/SignUpPage";
import ForgotPasswordPage from "../../features/auth/ForgotPasswordPage";
import ResetPasswordPage from "../../features/auth/ResetPasswordPage";
import VerifyEmailPage from "../../features/auth/VerifyEmailPage";
import DashboardPage from "../../features/profile/DashboardPage";
import PortfolioPage from "../../features/portfolio/PortfolioPage";
import TradePage from "../../features/trade/TradePage";
import ProfilePage from "../../features/profile/ProfilePage";
import PlaceholderPage from "../../features/placeholder/PlaceholderPage";
import RequireAuth from "./RequireAuth";
import PublicOnly from "./PublicOnly";

export default function AppRoutes() {
	return (
		<Routes>
			<Route element={<AuthLayout />}>
				<Route element={<PublicOnly />}>
					<Route path="/signin" element={<SignInPage />} />
					<Route path="/signup" element={<SignUpPage />} />
				</Route>
				<Route
					path="/forgot-password"
					element={<ForgotPasswordPage />}
				/>
				<Route path="/reset-password" element={<ResetPasswordPage />} />
			</Route>

			<Route element={<RequireAuth />}>
				<Route element={<AppLayout />}>
					<Route path="/dashboard" element={<DashboardPage />} />
					<Route
						path="/accounts/:externalId"
						element={<Navigate to="/profile" replace />}
					/>
					<Route
						path="/accounts/:externalId/portfolio"
						element={<PortfolioPage />}
					/>
					<Route
						path="/accounts/:externalId/trade"
						element={<TradePage />}
					/>
					<Route
						path="/accounts/:externalId/orders"
						element={
							<PlaceholderPage
								title="Orders"
								description="Review your account's simulated order history."
							/>
						}
					/>
					<Route
						path="/accounts/:externalId/watchlist"
						element={
							<PlaceholderPage
								title="Watchlist"
								description="Manage instruments saved for quick trading."
							/>
						}
					/>
					<Route path="/profile" element={<ProfilePage />} />
					<Route path="/profile/:userId" element={<ProfilePage />} />
					<Route path="/verify-email" element={<VerifyEmailPage />} />
				</Route>
			</Route>

			<Route path="/" element={<Navigate to="/signin" replace />} />
			<Route path="*" element={<Navigate to="/signin" replace />} />
		</Routes>
	);
}
