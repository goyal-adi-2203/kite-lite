import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useLocation, useNavigate } from "react-router-dom";
import { Alert, Stack } from "@mui/material";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";
import { confirmPasswordReset, requestPasswordReset } from "../../lib/api/auth";
import {
	passwordResetConfirmSchema,
	passwordResetRequestSchema,
	type PasswordResetConfirmValues,
} from "./recoverySchema";
import { getRecoveryErrorMessage } from "./recoveryErrors";
import { useResendCooldown } from "./useResendCooldown";

export default function ResetPasswordPage() {
	const location = useLocation();
	const navigate = useNavigate();
	const routeState = location.state as
		| { email?: unknown; requestSent?: unknown }
		| null;
	const initialEmail =
		typeof routeState?.email === "string" ? routeState.email : "";
	const requestSent = routeState?.requestSent === true;

	const [message, setMessage] = useState("");
	const resetMutation = useMutation({ mutationFn: confirmPasswordReset });
	const resendMutation = useMutation({ mutationFn: requestPasswordReset });
	const cooldown = useResendCooldown("auth.password-reset.cooldown");

	const {
		register,
		handleSubmit,
		getValues,
		clearErrors,
		setError,
		formState: { errors, isSubmitting },
	} = useForm<PasswordResetConfirmValues>({
		resolver: zodResolver(passwordResetConfirmSchema),
		defaultValues: {
			email: initialEmail,
			otp: "",
			newPassword: "",
			confirmPassword: "",
		},
	});

	async function resendCode() {
		clearErrors("root.server");
		setMessage("");

		const parsed = passwordResetRequestSchema.safeParse({
			email: getValues("email"),
		});
		if (!parsed.success) {
			setError("email", {
				type: "validate",
				message:
					parsed.error.issues[0]?.message ??
					"Enter a valid email address.",
			});
			return;
		}

		clearErrors("email");

		try {
			await resendMutation.mutateAsync(parsed.data.email);
			cooldown.startCooldown();
			setMessage(
				"If an account exists for that email, a new reset code has been requested.",
			);
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getRecoveryErrorMessage(
					error,
					"request-password-reset",
				),
			});
		}
	}

	const onSubmit = handleSubmit(async ({ email, otp, newPassword }) => {
		clearErrors("root.server");
		setMessage("");

		try {
			await resetMutation.mutateAsync({
				email,
				otp,
				new_password: newPassword,
			});
			navigate("/signin", {
				replace: true,
				state: {
					message: "Password reset. Sign in with your new password.",
				},
			});
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getRecoveryErrorMessage(
					error,
					"confirm-password-reset",
				),
			});
		}
	});

	return (
		<PageShell
			title="Reset password"
			description="Enter the code sent to your email and choose a new password."
		>
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				{requestSent && (
					<Alert severity="info" role="status">
						If an account exists for that email, a reset code has been sent.
					</Alert>
				)}
				<Stack
					component="form"
					onSubmit={onSubmit}
					noValidate
					spacing={2}
				>
					<TextField
						{...register("email")}
						label="Email"
						type="email"
						autoComplete="email"
						error={errors.email?.message}
					/>
					<TextField
						{...register("otp")}
						label="6-digit code"
						autoComplete="one-time-code"
						error={errors.otp?.message}
						slotProps={{
							htmlInput: { inputMode: "numeric", maxLength: 6 },
						}}
					/>
					<TextField
						{...register("newPassword")}
						label="New password"
						type="password"
						autoComplete="new-password"
						error={errors.newPassword?.message}
					/>
					<TextField
						{...register("confirmPassword")}
						label="Confirm new password"
						type="password"
						autoComplete="new-password"
						error={errors.confirmPassword?.message}
					/>

					<Button
						type="submit"
						loading={isSubmitting || resetMutation.isPending}
					>
						Reset password
					</Button>

					<Button
						type="button"
						variant="outlined"
						loading={resendMutation.isPending}
						disabled={cooldown.secondsRemaining > 0}
						onClick={() => void resendCode()}
					>
						{cooldown.secondsRemaining > 0
							? `Resend code in ${cooldown.secondsRemaining}s`
							: "Resend code"}
					</Button>

					{message && (
						<Alert severity="info" role="status">
							{message}
						</Alert>
					)}
					{errors.root?.server?.message && (
						<Alert severity="error" role="alert">
							{errors.root.server.message}
						</Alert>
					)}
				</Stack>
			</Stack>
		</PageShell>
	);
}
