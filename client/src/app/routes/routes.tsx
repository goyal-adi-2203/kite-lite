import { Navigate, Route, Routes } from "react-router-dom";
import AuthLayout from "../../components/layout/AuthLayout";
import AppLayout from "../../components/layout/AppLayout";
import SignInPage from "../../features/auth/SignInPage";
import SignUpPage from "../../features/auth/SignUpPage";
import ForgotPasswordPage from "../../features/auth/ForgotPasswordPage";
import ResetPasswordPage from "../../features/auth/ResetPasswordPage";
import VerifyEmailPage from "../../features/auth/VerifyEmailPage";
import DashboardPage from "../../features/profile/DashboardPage";
import AccountPage from "../../features/account/AccountPage";
import PortfolioPage from "../../features/portfolio/PortfolioPage";
import TradePage from "../../features/order/TradePage";
import ProfilePage from "../../features/profile/ProfilePage";

export default function AppRoutes() {
	return (
		<Routes>
			<Route element={<AuthLayout />}>
				<Route path="/signin" element={<SignInPage />} />
				<Route path="/signup" element={<SignUpPage />} />
				<Route
					path="/forgot-password"
					element={<ForgotPasswordPage />}
				/>
				<Route path="/reset-password" element={<ResetPasswordPage />} />
				<Route path="/verify-email" element={<VerifyEmailPage />} />
			</Route>

			<Route element={<AppLayout />}>
				<Route path="/dashboard" element={<DashboardPage />} />
				<Route path="/accounts/:accountId" element={<AccountPage />} />
				<Route
					path="/accounts/:accountId/portfolio"
					element={<PortfolioPage />}
				/>
				<Route
					path="/accounts/:accountId/trade"
					element={<TradePage />}
				/>
				<Route path="/profile" element={<ProfilePage />} />
			</Route>

			<Route path="/" element={<Navigate to="/signin" replace />} />
			<Route path="*" element={<Navigate to="/signin" replace />} />
		</Routes>
	);
}
