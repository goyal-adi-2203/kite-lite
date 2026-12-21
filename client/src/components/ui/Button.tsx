import type { ButtonHTMLAttributes, ReactNode } from "react";

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
	loading?: boolean;
	children: ReactNode;
};

export function Button({
	loading = false,
	disabled,
	children,
	type = "button",
	...props
}: ButtonProps) {
	return (
		<button
			{...props}
			type={type}
			disabled={disabled || loading}
			aria-busy={loading || undefined}
		>
			{loading ? "Loading…" : children}
		</button>
	);
}
