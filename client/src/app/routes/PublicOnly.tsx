import { Navigate, Outlet } from "react-router-dom";
import { FeedbackState } from "../../components/ui/FeedbackState";
import { useAuth } from "../../lib/auth/useAuth";

export default function PublicOnly() {
	const { status, retryBootstrap } = useAuth();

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

	if (status === "authenticated") {
		return <Navigate to="/dashboard" replace />;
	}

	return <Outlet />;
}
