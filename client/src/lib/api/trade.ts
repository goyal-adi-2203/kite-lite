import { ACCOUNTS_URL } from "../envVars";
import { apiRequest } from "./client";
import type {
	PlaceMarketOrderRequest,
	PlaceMarketOrderResponse,
} from "./types";

export async function placeMarketOrder(
	externalId: string,
	request: PlaceMarketOrderRequest,
): Promise<PlaceMarketOrderResponse> {
	return apiRequest<PlaceMarketOrderResponse>(
		`${ACCOUNTS_URL}/${encodeURIComponent(externalId)}/orders`,
		{
			method: "POST",
			body: request,
		},
	);
}
