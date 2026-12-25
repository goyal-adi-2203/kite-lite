import { useMutation } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useNavigate } from "react-router-dom";
import { Alert, Stack } from "@mui/material";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";
import { requestPasswordReset } from "../../lib/api/auth";
import { getRecoveryErrorMessage } from "./recoveryErrors";
import { passwordResetRequestSchema, type PasswordResetRequestValues } from "./recoverySchema";
import { useResendCooldown } from "./useResendCooldown";

export default function ForgotPasswordPage() {
	const navigate = useNavigate();
	const mutation = useMutation({ mutationFn: requestPasswordReset });
	const cooldown = useResendCooldown("auth.password-reset.cooldown");

	const {
		register,
		handleSubmit,
		clearErrors,
		setError,
		formState: { errors, isSubmitting },
	} = useForm<PasswordResetRequestValues>({
		resolver: zodResolver(passwordResetRequestSchema),
		defaultValues: { email: "" },
	});

	const onSubmit = handleSubmit(async ({ email }) => {
		clearErrors("root.server");
		cooldown.startCooldown();

		try {
			await mutation.mutateAsync(email);
			navigate("/reset-password", {
				replace: true,
				state: {
					email,
					requestSent: true,
				},
			});
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getRecoveryErrorMessage(
					error,
					"request-password-reset",
				),
			});
		}
	});

	return (
		<PageShell
			title="Forgot password"
			description="Enter your email to request a password reset code."
		>
			<Stack
				component="form"
				onSubmit={onSubmit}
				noValidate
				spacing={2}
				sx={{ mt: 3, maxWidth: 400 }}
			>
				<TextField
					{...register("email")}
					label="Email"
					type="email"
					autoComplete="email"
					error={errors.email?.message}
				/>

				<Button
					type="submit"
					loading={isSubmitting || mutation.isPending}
					disabled={cooldown.secondsRemaining > 0}
				>
					{cooldown.secondsRemaining > 0
						? `Try again in ${cooldown.secondsRemaining}s`
						: "Send reset code"}
				</Button>

				{errors.root?.server?.message && (
					<Alert severity="error" role="alert">
						{errors.root.server.message}
					</Alert>
				)}
			</Stack>
		</PageShell>
	);
}
