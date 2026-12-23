import { Button as MuiButton, CircularProgress } from "@mui/material";
import type { ButtonProps as MuiButtonProps } from "@mui/material/Button";
import type { ReactNode } from "react";

type ButtonProps = Omit<MuiButtonProps, "children" | "loading"> & {
	loading?: boolean;
	children: ReactNode;
};

export function Button({
	loading = false,
	disabled,
	children,
	type = "button",
	variant = "contained",
	...props
}: ButtonProps) {
	return (
		<MuiButton
			{...props}
			type={type}
			variant={variant}
			disabled={disabled || loading}
			aria-busy={loading || undefined}
		>
			{loading ? (
				<>
					<CircularProgress size={18} color="inherit" aria-label="Loading" />
					<span>Loading…</span>
				</>
			) : (
				children
			)}
		</MuiButton>
	);
}
