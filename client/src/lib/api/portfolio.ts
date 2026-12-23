import { ACCOUNTS_URL } from "../envVars";
import { apiRequest } from "./client";
import {
    normalizeLegacyPortfolio,
	normalizePortfolio,
	type ApiResponse,
	type Portfolio,
	type PortfolioPayload,
} from "./types";


export async function getPortfolio(externalId: string): Promise<Portfolio> {
	const response = await apiRequest<
		ApiResponse<PortfolioPayload> | PortfolioPayload
	>(
		`${ACCOUNTS_URL}/${encodeURIComponent(externalId)}/portfolio`,
	);

	const payload = "data" in response ? response.data : response;
	const portfolio = payload.portfolio;

	if ("available_balance" in portfolio) {
		return normalizePortfolio(portfolio);
	}

	return normalizeLegacyPortfolio(portfolio);
}