import { INSTRUMENTS_URL } from "../envVars";
import { apiRequest } from "./client";
import {
	normalizeInstrument,
	type ApiResponse,
	type Instrument,
	type InstrumentSearchResponse,
} from "./types";

export async function searchInstruments(query: string): Promise<Instrument[]> {
	const response = await apiRequest<ApiResponse<InstrumentSearchResponse>>(
		`${INSTRUMENTS_URL}?q=${encodeURIComponent(query)}`,
	);
	return response.data.instruments.map(normalizeInstrument);
}
