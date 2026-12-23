import { ACCOUNTS_URL } from "../envVars";
import { apiRequest } from "./client";
import {
	normalizeAccount,
	type Account,
	type AccountDto,
	type AccountsResponse,
	type ApiResponse,
} from "./types";

export async function getAccounts(): Promise<Account[]> {
	const response = await apiRequest<ApiResponse<AccountsResponse>>(ACCOUNTS_URL);
	return response.data.accounts.map(normalizeAccount);
}

export async function getAccount(externalId: string): Promise<Account> {
	const response = await apiRequest<ApiResponse<AccountDto>>(
		`${ACCOUNTS_URL}/${encodeURIComponent(externalId)}`,
	);
	return normalizeAccount(response.data);
}