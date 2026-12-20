type AccountSelectorProps = {
    accountId: string
    onChange: (accountId: string) => void
}


export default function AccountSelector({
    accountId, onChange
}: AccountSelectorProps) {
	return (
		<label>
			<span className="sr-only">Selected account</span>
			<select
				value={accountId}
				onChange={(event) => onChange(event.target.value)}
				className="rounded-lg border px-3 py-2 text-sm"
			>
				<option value="1">Account 1</option>
				<option value="2">Account 2</option>
			</select>
		</label>
	);
}
