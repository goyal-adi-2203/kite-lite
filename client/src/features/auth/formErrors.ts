import { ApiError } from "../../lib/api/client";

type AuthAction = "sign-in" | "sign-up";

export function getAuthFormError(error: unknown, action: AuthAction): string {
	if (!(error instanceof ApiError)) {
		return `Unable to ${action === "sign-in" ? "sign in" : "create your account"}. Check your connection and try again.`;
	}

	if (error.status === 400) {
		return "Some submitted information is invalid. Check the fields and try again.";
	}

	if (error.status === 401 && action === "sign-in") {
		return "Email or password is incorrect.";
	}

	if (error.status === 409 && action === "sign-up") {
		return "An account with this email already exists.";
	}

	if (error.status === 429) {
		return "Too many attempts. Wait a little and try again.";
	}

	if (error.status >= 500) {
		return "The service is temporarily unavailable. Try again shortly.";
	}

	return `Unable to ${action === "sign-in" ? "sign in" : "create your account"}. Please try again.`;
}
