import { ApiError } from "../../lib/api/client";

export type RecoveryAction =
    | "request-password-reset"
    | "confirm-password-reset"
    | "request-email-verification"
    | "confirm-email-verification";

export function getRecoveryErrorMessage(
    error: unknown,
    action: RecoveryAction,
): string {
    if (!(error instanceof ApiError)) {
        return "The request could not reach the service. Check your connection and try again.";
    }

    if (error.status === 401) {
        return "Your session expired. Sign in again and retry.";
    }

    if (error.status === 429) {
        return action === "confirm-email-verification"
            ? "Too many incorrect attempts. Request a new code."
            : "A code was sent recently. Wait for the countdown before requesting another.";
    }

    if (error.status === 400) {
        if (action === "confirm-password-reset") {
            return "The code is invalid or expired, or the new password was rejected.";
        }
        if (action === "confirm-email-verification") {
            return "The code is invalid or expired.";
        }
        return "The request could not be processed. Check the fields and try again.";
    }

    if (error.status >= 500) {
        return "The service is temporarily unavailable. Try again shortly.";
    }

    return "The request could not be completed. Try again.";
}