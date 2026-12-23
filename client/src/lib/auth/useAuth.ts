import { createContext, useContext } from "react";
import type { Credentials } from "../api/auth";
import type { PublicUser } from "../api/types";

export type AuthStatus =
	| "loading"
	| "authenticated"
	| "unauthenticated"
	| "error";

export const sessionKey = ["auth", "me"] as const;

export type AuthContextValue = {
	status: AuthStatus;
	user: PublicUser | null;
	error: Error | null;
	signIn: (input: Credentials) => Promise<PublicUser>;
	signUp: (
		input: Credentials,
	) => Promise<{ user: PublicUser; accountExternalId: string }>;
	logout: () => Promise<void>;
	logoutAll: () => Promise<void>;
	retryBootstrap: () => Promise<void>;
};

export const AuthContext = createContext<AuthContextValue | null>(null);

export function useAuth(): AuthContextValue {
	const auth = useContext(AuthContext);

	if (!auth) {
		throw new Error("useAuth must be used inside AuthProvider");
	}

	return auth;
}
