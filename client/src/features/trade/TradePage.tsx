import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import { MarketOrderForm } from "./MarketOrderForm";
import { Alert } from "@mui/material";

export default function TradePage() {
	const { externalId } = useParams();
	return (
		<PageShell
			title="Trade"
			description="Place simulated market orders in your selected account."
		>
			{externalId ? (
				<MarketOrderForm externalId={externalId} />
			) : (
				<Alert severity="error" role="alert">
					An account must be selected before placing an order.
				</Alert>
			)}
		</PageShell>
	);
}
