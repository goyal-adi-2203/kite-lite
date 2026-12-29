import PageShell from "../PageShell";
import { useParams, useSearchParams } from "react-router-dom";
import { MarketOrderForm } from "./MarketOrderForm";
import { Alert } from "@mui/material";
import type { Instrument } from "../../lib/api/types";

export default function TradePage() {
	const { externalId } = useParams();

	const [searchParams] = useSearchParams();
	const instrumentId = searchParams.get("instrumentId");
	const exchange = searchParams.get("exchange");
	const symbol = searchParams.get("symbol");
	const name = searchParams.get("name");
	const currency = searchParams.get("currency");

	const parsedInstrumentId =
		instrumentId && /^[1-9]\d*$/.test(instrumentId)
			? Number(instrumentId)
			: null;

	const initialInstrument: Instrument | null =
		parsedInstrumentId !== null && Number.isSafeInteger(parsedInstrumentId)
			? {
					id: parsedInstrumentId,
					exchange: exchange ?? "",
					symbol: symbol ?? `Instrument ${parsedInstrumentId}`,
					name,
					currency: currency ?? "",
				}
			: null;

	return (
		<PageShell
			title="Trade"
			description="Place simulated market orders in your selected account."
			maxWidth={760}
		>
			{externalId ? (
				<MarketOrderForm
					externalId={externalId}
					initialInstrument={initialInstrument}
				/>
			) : (
				<Alert severity="error" role="alert">
					An account must be selected before placing an order.
				</Alert>
			)}
		</PageShell>
	);
}
