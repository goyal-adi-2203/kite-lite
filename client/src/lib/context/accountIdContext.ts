import { createContext, createElement, useContext } from "react";
import type { ReactNode } from "react";

const AccountIdContext = createContext<string | null>(null);

type AccountIdProviderProps = {
	accountId: string;
	children: ReactNode;
};

export function AccountIdProvider({
	accountId,
	children,
}: AccountIdProviderProps) {
	return createElement(AccountIdContext.Provider, { value: accountId }, children);
}

export function useSelectedAccountId() {
	return useContext(AccountIdContext);
}
