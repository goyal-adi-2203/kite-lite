import { useId, type SelectHTMLAttributes } from "react";

type SelectOption = {
	value: string;
	label: string;
};

type SelectFieldProps = Omit<
	SelectHTMLAttributes<HTMLSelectElement>,
	"value" | "defaultValue" | "onChange" | "aria-invalid"
> & {
	label: string;
	value: string;
	options: SelectOption[];
	error?: string;
	onChange: (value: string) => void;
};

export function SelectField({
	label,
	error,
	id,
	value,
	options,
	onChange,
	"aria-describedby": describedBy,
	...selectProps
}: SelectFieldProps) {
	const generatedId = useId();
	const fieldId = id ?? generatedId;
	const errorId = `${fieldId}-error`;
	const ariaDescribedBy = [describedBy, error ? errorId : undefined]
		.filter(Boolean)
		.join(" ") || undefined;

	return (
		<div>
			<label htmlFor={fieldId}>{label}</label>
			<select
				{...selectProps}
				id={fieldId}
				value={value}
				onChange={(event) => onChange(event.currentTarget.value)}
				aria-invalid={Boolean(error)}
				aria-describedby={ariaDescribedBy}
			>
				{options.map((option) => (
					<option key={option.value} value={option.value}>
						{option.label}
					</option>
				))}
			</select>
			{error && <div id={errorId}>{error}</div>}
		</div>
	);
}
