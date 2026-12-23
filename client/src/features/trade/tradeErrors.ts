import { ApiError } from "../../lib/api/client";

export function getOrderErrorMessage(error: unknown): string {
    if (!(error instanceof ApiError)) {
        return "Couldn't place the order. Check your connection and try again.";
    }

    const message = error.message.toLowerCase();

    if (error.status === 401) {
        return "Your session expired. Sign in again before placing an order.";
    }

    if (error.status === 403) {
        return "You don't have access to this account.";
    }

    if (error.status === 404) {
        return message.includes("instrument")
            ? "That instrument could not be found."
            : "This account could not be found.";
    }

    if (error.status === 409) {
        if (message.includes("insufficient virtual cash")) {
            return "There isn't enough virtual cash for this order.";
        }
        if (message.includes("insufficient position")) {
            return "There aren't enough units in this position to sell.";
        }
        return "The account can't accept this order.";
    }

    if (error.status === 400) {
        return error.message;
    }

    if (error.status >= 500) {
        return "The service couldn't place the order. Your values are retained; you can retry.";
    }

    return "Couldn't place the order. Check your values and try again.";
}