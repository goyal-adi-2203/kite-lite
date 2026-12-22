import { useCallback, useMemo, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
	getMe,
	logout as logoutRequest,
	logoutAll as logoutAllRequest,
	signIn as signInRequest,
	signUp as signUpRequest,
} from "../api/auth";
import { ApiError } from "../api/client";
import type { PublicUser } from "../api/types";
import {
	AuthContext,
	sessionKey,
	type AuthStatus,
} from "./useAuth";

export default function AuthProvider({ children }: { children: ReactNode }) {
	const queryClient = useQueryClient();
	const session = useQuery<PublicUser | null, Error>({
		queryKey: sessionKey,
		queryFn: async () => {
			try {
				return await getMe();
			} catch (error) {
				if (error instanceof ApiError && error.status === 401) {
					return null;
				}

				throw error;
			}
		},
		retry: false,
	});

	const signIn = useCallback(
		async (input: { email: string; password: string }) => {
			const user = await signInRequest(input);
			queryClient.setQueryData(sessionKey, user);
			return user;
		},
		[queryClient],
	);

	const signUp = useCallback(
		(input: { email: string; password: string }) => signUpRequest(input),
		[],
	);

	const clearPrivateQueries = useCallback(() => {
		queryClient.removeQueries({
			predicate: (query) => query.queryKey[0] !== "auth",
		});
	}, [queryClient]);

	const logout = useCallback(async () => {
		await logoutRequest();
		clearPrivateQueries();
		queryClient.setQueryData(sessionKey, null);
	}, [clearPrivateQueries, queryClient]);

	const logoutAll = useCallback(async () => {
		await logoutAllRequest();
		clearPrivateQueries();
		queryClient.setQueryData(sessionKey, null);
	}, [clearPrivateQueries, queryClient]);

	const status: AuthStatus = session.isPending
		? "loading"
		: session.isError
			? "error"
			: session.data
				? "authenticated"
				: "unauthenticated";

	const refetchSession = session.refetch;
	const retryBootstrap = useCallback(async () => {
		await refetchSession();
	}, [refetchSession]);

	const value = useMemo(
		() => ({
			status,
			user: session.data ?? null,
			error: session.error ?? null,
			signIn,
			signUp,
			logout,
			logoutAll,
			retryBootstrap,
		}),
		[
			status,
			session.data,
			session.error,
			signIn,
			signUp,
			logout,
			logoutAll,
			retryBootstrap,
		],
	);

	return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
