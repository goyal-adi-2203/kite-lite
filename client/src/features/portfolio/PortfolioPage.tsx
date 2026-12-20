import PageShell from "../PageShell";
import { useParams } from "react-router-dom";

export default function PortfolioPage() {
	const { accountId } = useParams();
	return (
		<PageShell title="Portfolio">
			<p>Account ID: {accountId}</p>
			<p>No positions</p>
		</PageShell>
	);
}
