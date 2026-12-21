import { SelectField } from "../ui/SelectField";

type AccountSelectorProps = {
	accountId: string;
	onChange: (accountId: string) => void;
};

export default function AccountSelector({
	accountId,
	onChange,
}: AccountSelectorProps) {
	return (
		<SelectField
			id="selected-account"
			label="Selected account"
			value={accountId}
			options={[
				{ value: "1", label: "Account 1" },
				{ value: "2", label: "Account 2" },
			]}
			onChange={onChange}
			fullWidth={false}
			size="small"
		/>
	);
}
