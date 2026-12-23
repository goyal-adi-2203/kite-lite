import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { PlaceMarketOrderRequest } from "../../lib/api/types";
import { placeMarketOrder } from "../../lib/api/trade";
import { accountKeys } from "../account/queries";

export function usePlaceMarketOrder (externalId: string) {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (req: PlaceMarketOrderRequest) => placeMarketOrder(externalId, req),
        onSuccess: () => {
            void queryClient.invalidateQueries({
                queryKey: accountKeys.list(),
            });
            void queryClient.invalidateQueries({
                queryKey: accountKeys.detail(externalId),
            });
            void queryClient.invalidateQueries({
                queryKey: accountKeys.portfolio(externalId),
            });
        },
    });
}
