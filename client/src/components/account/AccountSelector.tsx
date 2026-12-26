import type { Account } from "../../lib/api/types";
import { SelectField } from "../ui/SelectField";
import {
	Alert,
	Button,
	Chip,
	CircularProgress,
	Stack,
	Typography,
} from "@mui/material";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";

type AccountSelectorProps = {
    accounts: Account[];
	externalId: string | null;
    loading: boolean;
    error: Error | null;
    onRetry: () => void;
	onChange: (externalId: string) => void;
};

export default function AccountSelector({
	accounts,
	externalId,
	loading,
	error,
	onRetry,
	onChange,
}: AccountSelectorProps) {
	if (loading) {
		return (
			<Stack
				direction="row"
				spacing={1}
				sx={{ alignItems: "center" }}
				role="status"
				aria-live="polite"
			>
				<CircularProgress size={16} aria-label="Loading accounts" />
				<Typography variant="body2" color="text.secondary">
					Loading accounts
				</Typography>
			</Stack>
		);
	}

	if (error) {
		return (
			<Alert
				severity="error"
				role="alert"
				action={
					<Button color="inherit" size="small" onClick={onRetry}>
						Retry
					</Button>
				}
				sx={{ py: 0, alignItems: "center" }}
			>
				<Typography variant="body2">Couldn’t load accounts.</Typography>
			</Alert>
		);
	}

	if (accounts.length === 0) {
		return (
			<Chip
				icon={<AccountBalanceWalletOutlinedIcon />}
				label="No accounts"
				variant="outlined"
				role="status"
				aria-live="polite"
			/>
		);
	}

	return (
		<SelectField
			id="selected-account"
			label="Selected account"
			value={
				accounts.some((account) => account.externalId === externalId)
					? externalId ?? ""
					: ""
			}
			options={accounts.map((account) => ({
				value: account.externalId,
				label: account.externalId,
			}))}
			onChange={onChange}
			fullWidth={false}
			size="small"
		/>
	);
}
