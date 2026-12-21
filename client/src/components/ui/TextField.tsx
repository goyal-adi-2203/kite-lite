import { TextField as MuiTextField } from "@mui/material";
import type { TextFieldProps as MuiTextFieldProps } from "@mui/material/TextField";
import { forwardRef, useId, type ReactNode } from "react";

type TextFieldProps = Omit<
	MuiTextFieldProps,
	"error" | "helperText" | "id" | "label"
> & {
	id?: string;
	label: string;
	error?: string;
	helperText?: ReactNode;
};

export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(
	function TextField({ id, label, error, helperText, ...props }, ref) {
		const generatedId = useId();
		const fieldId = id ?? generatedId;
		const helperTextId = `${fieldId}-helper-text`;
		const helperContent = error ?? helperText;

		return (
			<MuiTextField
				{...props}
				id={fieldId}
				label={label}
				error={Boolean(error)}
				helperText={helperContent}
				inputRef={ref}
				slotProps={{
					htmlInput: {
						"aria-describedby": helperContent ? helperTextId : undefined,
					},
					formHelperText: {
						id: helperContent ? helperTextId : undefined,
					},
				}}
			/>
		);
	},
);
