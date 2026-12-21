import {
	FormControl,
	FormHelperText,
	InputLabel,
	MenuItem,
	Select,
} from "@mui/material";
import { useId } from "react";

type SelectOption = {
	value: string;
	label: string;
};

type SelectFieldProps = {
	id?: string;
	name?: string;
	label: string;
	value: string;
	options: SelectOption[];
	error?: string;
	disabled?: boolean;
	required?: boolean;
	fullWidth?: boolean;
	size?: "small" | "medium";
	onChange: (value: string) => void;
};

export function SelectField({
	id,
	name,
	label,
	value,
	options,
	error,
	disabled,
	required,
	fullWidth = true,
	size = "medium",
	onChange,
}: SelectFieldProps) {
	const generatedId = useId();
	const fieldId = id ?? generatedId;
	const labelId = `${fieldId}-label`;
	const helperTextId = `${fieldId}-helper-text`;

	return (
		<FormControl
			fullWidth={fullWidth}
			error={Boolean(error)}
			disabled={disabled}
			required={required}
			size={size}
		>
			<InputLabel id={labelId} size={size}>{label}</InputLabel>
			<Select
				id={fieldId}
				name={name}
				labelId={labelId}
				label={label}
				value={value}
				size={size}
				onChange={(event) => onChange(String(event.target.value))}
				inputProps={{
					"aria-describedby": error ? helperTextId : undefined,
				}}
			>
				{options.map((option) => (
					<MenuItem key={option.value} value={option.value}>
						{option.label}
					</MenuItem>
				))}
			</Select>
			{error && <FormHelperText id={helperTextId}>{error}</FormHelperText>}
		</FormControl>
	);
}
