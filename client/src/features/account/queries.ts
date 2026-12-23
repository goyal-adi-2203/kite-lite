import { useQuery } from "@tanstack/react-query";
import { getAccount, getAccounts } from "../../lib/api/accounts";
import { getPortfolio } from "../../lib/api/portfolio";

export const accountKeys = {
	all: ["accounts"] as const,
	list: () => [...accountKeys.all, "list"] as const,
	detail: (externalId: string) =>
		[...accountKeys.all, "detail", externalId] as const,
	portfolio: (externalId: string) =>
		[...accountKeys.all, "portfolio", externalId] as const,
};

export function useAccountsQuery() {
	return useQuery({
		queryKey: accountKeys.list(),
		queryFn: getAccounts,
	});
}

export function useAccountQuery(externalId: string | undefined) {
	return useQuery({
		queryKey: accountKeys.detail(externalId ?? ""),
		queryFn: () => {
			if (!externalId) {
				throw new Error("An account external ID is required.");
			}
			return getAccount(externalId);
		},
		enabled: Boolean(externalId),
	});
}

export function usePortfolioQuery(externalId: string | undefined) {
	return useQuery({
		queryKey: accountKeys.portfolio(externalId ?? ""),
		queryFn: () => {
			if (!externalId) {
				throw new Error("An account external ID is required.");
			}
			return getPortfolio(externalId);
		},
		enabled: Boolean(externalId),
	});
}