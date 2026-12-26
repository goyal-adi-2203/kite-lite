import { ApiError } from "../../lib/api/client";

export function getAccountDataErrorMessage(error: unknown): string {
	if (error instanceof ApiError) {
		if (error.status === 401)
			return "Your session has expired. Sign in again.";
		if (error.status === 403)
			return "You don't have access to this account.";
		if (error.status === 404) return "This account could not be found.";
		if (error.status >= 500)
			return "The service is temporarily unavailable.";
		if (error.status === 400) return "The account ID is invalid.";
	}

	return "Couldn't load account data. Check your connection and try again.";
}

export function getLogoutErrorMessage(error: unknown): string {
	if (error instanceof ApiError && error.status === 401) {
		return "Your session could not be verified. Try signing in again.";
	}

	if (error instanceof ApiError && error.status >= 500) {
		return "The service couldn't end your session. Try again shortly.";
	}

	return "Couldn't end your session. Check your connection and try again.";
}
