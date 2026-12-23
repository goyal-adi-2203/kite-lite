import { Navigate, Outlet, useLocation } from "react-router-dom";
import { FeedbackState } from "../../components/ui/FeedbackState";
import { useAuth } from "../../lib/auth/useAuth";

export default function RequireAuth() {
	const { status, retryBootstrap } = useAuth();
	const location = useLocation();

	if (status === "loading") {
		return (
			<FeedbackState
				status="loading"
				message="Checking your session…"
			/>
		);
	}

	if (status === "error") {
		return (
			<FeedbackState
				status="error"
				message="We couldn't check your session. Check your connection and try again."
				onRetry={() => {
					void retryBootstrap();
				}}
			/>
		);
	}

	if (status === "unauthenticated") {
		return (
			<Navigate
				to="/signin"
				state={{ from: location }}
				replace
			/>
		);
	}

	return <Outlet />;
}
