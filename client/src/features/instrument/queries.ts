import { useQuery } from "@tanstack/react-query";
import { searchInstruments } from "../../lib/api/instruments";

export const instrumentKeys = {
	all: ["instrument"] as const,
	instrumentSearch: (query: string) =>
		[...instrumentKeys.all, "instrument-search", query] as const,
};

export function useInstrumentSearch(query: string) {
    const normalized = query.trim();
    return useQuery({
        queryKey: instrumentKeys.instrumentSearch(normalized),
        queryFn: () => searchInstruments(normalized),
        enabled: normalized.length >= 2
    })
}