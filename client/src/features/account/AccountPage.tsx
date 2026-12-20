import PageShell from "../PageShell";
import { useParams } from "react-router-dom";

export default function AccountPage() {
	const { accountId } = useParams();
	return (
		<PageShell title="Account">
			<p>Account ID: {accountId}</p>
			<p>Account summary and balance will appear here.</p>
		</PageShell>
	);
}
