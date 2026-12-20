import PageShell from "../PageShell";
import { useParams } from "react-router-dom";

export default function TradePage() {
	const { accountId } = useParams();
	return (
		<PageShell title="Trade">
			<p>Account ID: {accountId}</p>
			<p>BUY / SELL</p>
			<p>Instrument ID</p>
			<p>Quantity</p>
			<p>Order type: MARKET</p>
			<p>Fixed simulated price: Rs100.00</p>
		</PageShell>
	);
}
