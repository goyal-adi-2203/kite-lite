import { useId, type InputHTMLAttributes } from "react";

type TextFieldProps = InputHTMLAttributes<HTMLInputElement> & {
	label: string;
	error?: string;
};

export function TextField({ label, error, id, ...props }: TextFieldProps) {
	const generatedId = useId();
	const fieldId = id ?? generatedId;
	const errorId = `${fieldId}-error`;

	return (
		<div>
			<label htmlFor={fieldId}>{label}</label>
			<input
				{...props}
				id={fieldId}
				aria-invalid={Boolean(error)}
				aria-describedby={
					[
						props["aria-describedby"],
						error ? errorId : undefined,
					]
						.filter(Boolean)
						.join(" ") || undefined
				}
			/>
			{error && <div id={errorId}>{error}</div>}
		</div>
	);
}
