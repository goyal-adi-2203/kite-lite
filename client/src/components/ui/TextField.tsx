import {
	IconButton,
	InputAdornment,
	TextField as MuiTextField,
} from "@mui/material";
import type {
	TextFieldOwnerState,
	TextFieldProps as MuiTextFieldProps,
} from "@mui/material/TextField";
import VisibilityOffOutlinedIcon from "@mui/icons-material/VisibilityOffOutlined";
import VisibilityOutlinedIcon from "@mui/icons-material/VisibilityOutlined";
import { forwardRef, useId, useState, type ReactNode } from "react";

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
		const [passwordVisible, setPasswordVisible] = useState(false);
		const isPassword = props.type === "password";
		const inputType =
			isPassword && passwordVisible ? "text" : props.type;
		const existingInputSlotProps = props.slotProps?.input;
		const visibilityControl = isPassword ? (
			<InputAdornment position="end">
				<IconButton
					aria-label={passwordVisible ? "Hide password" : "Show password"}
					aria-pressed={passwordVisible}
					disabled={props.disabled}
					edge="end"
					onClick={() => setPasswordVisible((visible) => !visible)}
					onMouseDown={(event) => event.preventDefault()}
					size="small"
				>
					{passwordVisible ? (
						<VisibilityOffOutlinedIcon fontSize="small" />
					) : (
						<VisibilityOutlinedIcon fontSize="small" />
					)}
				</IconButton>
			</InputAdornment>
		) : null;
		const inputSlotProps = isPassword
			? typeof existingInputSlotProps === "function"
				? (ownerState: TextFieldOwnerState) => {
						const currentProps = existingInputSlotProps(ownerState);
						return {
							...currentProps,
							endAdornment: (
								<>
									{currentProps.endAdornment}
									{visibilityControl}
								</>
							),
						};
					}
				: {
						...existingInputSlotProps,
						endAdornment: (
							<>
								{existingInputSlotProps?.endAdornment}
								{visibilityControl}
							</>
						),
					}
			: existingInputSlotProps;

		return (
			<MuiTextField
				{...props}
				type={inputType}
				id={fieldId}
				label={label}
				error={Boolean(error)}
				helperText={helperContent}
				inputRef={ref}
				slotProps={{
					...props.slotProps,
					input: inputSlotProps,
					htmlInput: {
						...props.slotProps?.htmlInput,
						"aria-describedby": helperContent ? helperTextId : undefined,
					},
					formHelperText: {
						...props.slotProps?.formHelperText,
						id: helperContent ? helperTextId : undefined,
					},
				}}
			/>
		);
	},
);
