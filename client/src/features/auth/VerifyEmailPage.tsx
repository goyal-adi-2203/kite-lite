import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Alert, Stack, Typography } from "@mui/material";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";
import {
	confirmEmailVerification,
	requestEmailVerification,
} from "../../lib/api/auth";
import { ApiError } from "../../lib/api/client";
import { sessionKey } from "../../lib/auth/useAuth";
import { useAuth } from "../../lib/auth/useAuth";
import {
	emailVerificationSchema,
	type EmailVerificationValues,
} from "./recoverySchema";
import { getRecoveryErrorMessage } from "./recoveryErrors";
import { useResendCooldown } from "./useResendCooldown";

export default function VerifyEmailPage() {
	const { user } = useAuth();
	const queryClient = useQueryClient();
	const [message, setMessage] = useState("");
	const requestMutation = useMutation({
		mutationFn: requestEmailVerification,
	});
	const confirmMutation = useMutation({
		mutationFn: confirmEmailVerification,
	});
	const cooldown = useResendCooldown("auth.email-verification.cooldown");

	const {
		register,
		handleSubmit,
		clearErrors,
		setError,
		reset,
		formState: { errors, isSubmitting },
	} = useForm<EmailVerificationValues>({
		resolver: zodResolver(emailVerificationSchema),
		defaultValues: { otp: "" },
	});

	async function sendCode() {
		clearErrors("root.server");
		setMessage("");

		try {
			await requestMutation.mutateAsync();
			cooldown.startCooldown();
			setMessage("If eligible, a verification code has been sent.");
		} catch (error) {
			if (error instanceof ApiError && error.status === 429) {
				cooldown.startCooldown();
			}
			setError("root.server", {
				type: "server",
				message: getRecoveryErrorMessage(
					error,
					"request-email-verification",
				),
			});
		}
	}

	const onSubmit = handleSubmit(async ({ otp }) => {
		clearErrors("root.server");
		setMessage("");

		try {
			await confirmMutation.mutateAsync(otp);
			await queryClient.invalidateQueries({ queryKey: sessionKey });
			reset({ otp: "" });
			setMessage("Your email has been verified.");
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getRecoveryErrorMessage(
					error,
					"confirm-email-verification",
				),
			});
		}
	});

	if (user?.emailVerified) {
		return (
			<PageShell title="Verify your email">
				<Alert severity="success" role="status">
					Your email is already verified.
				</Alert>
			</PageShell>
		);
	}

	return (
		<PageShell
			title="Verify your email"
			description="Request a code, then enter it to verify your signed-in account."
		>
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 400 }}>
				<Typography>
					A verification code will be sent to{" "}
					{user?.email ?? "your email"}.
				</Typography>

				<Button
					type="button"
					variant="outlined"
					loading={requestMutation.isPending}
					disabled={cooldown.secondsRemaining > 0}
					onClick={() => void sendCode()}
				>
					{cooldown.secondsRemaining > 0
						? `Resend code in ${cooldown.secondsRemaining}s`
						: "Send verification code"}
				</Button>

				<Stack
					component="form"
					onSubmit={onSubmit}
					noValidate
					spacing={2}
				>
					<TextField
						{...register("otp")}
						label="6-digit code"
						autoComplete="one-time-code"
						error={errors.otp?.message}
						slotProps={{
							htmlInput: { inputMode: "numeric", maxLength: 6 },
						}}
					/>
					<Button
						type="submit"
						loading={isSubmitting || confirmMutation.isPending}
					>
						Verify email
					</Button>
				</Stack>

				{message && (
					<Alert severity="success" role="status">
						{message}
					</Alert>
				)}
				{errors.root?.server?.message && (
					<Alert severity="error" role="alert">
						{errors.root.server.message}
					</Alert>
				)}
			</Stack>
		</PageShell>
	);
}
