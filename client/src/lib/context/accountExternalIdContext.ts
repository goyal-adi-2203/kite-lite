import { createContext, createElement, useContext } from "react";
import type { ReactNode } from "react";

const AccountExternalIdContext = createContext<string | null>(null);

type AccountExternalIdProviderProps = {
	externalId: string | null;
	children: ReactNode;
};

export function AccountExternalIdProvider({
	externalId,
	children,
}: AccountExternalIdProviderProps) {
	return createElement(
		AccountExternalIdContext.Provider,
		{ value: externalId },
		children,
	);
}

export function useSelectedAccountExternalId() {
	return useContext(AccountExternalIdContext);
}
