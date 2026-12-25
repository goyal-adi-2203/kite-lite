import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import {
	Alert,
	Box,
	Card,
	CardContent,
	Stack,
	Typography,
} from "@mui/material";
import MarkEmailReadOutlinedIcon from "@mui/icons-material/MarkEmailReadOutlined";
import SendOutlinedIcon from "@mui/icons-material/SendOutlined";
import VerifiedOutlinedIcon from "@mui/icons-material/VerifiedOutlined";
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
			<PageShell
				title="Verify your email"
				description="Your account is ready."
			>
				<Card variant="outlined" sx={{ mt: 3, maxWidth: 560 }}>
					<CardContent sx={{ p: { xs: 3, sm: 4 } }}>
						<Stack
							spacing={2}
							sx={{ alignItems: "center", textAlign: "center" }}
						>
							<Box
								aria-hidden="true"
								sx={{
									display: "grid",
									placeItems: "center",
									width: 104,
									height: 104,
									borderRadius: "50%",
									color: "success.main",
									bgcolor: "action.hover",
									border: 1,
									borderColor: "divider",
								}}
							>
								<VerifiedOutlinedIcon sx={{ fontSize: 60 }} />
							</Box>
							<Typography variant="h6" sx={{ fontWeight: 700 }}>
								Email verified
							</Typography>
							<Typography color="text.secondary">
								Your email address is confirmed and your account is ready.
							</Typography>
							<Alert severity="success" role="status" sx={{ width: "100%" }}>
								You’re all set.
							</Alert>
						</Stack>
					</CardContent>
				</Card>
			</PageShell>
		);
	}

	return (
		<PageShell
			title="Email verification"
			description="Confirm your email address to complete your account setup."
		>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 560 }}>
				<CardContent sx={{ p: { xs: 2.5, sm: 3.5 } }}>
					<Stack spacing={2.5} sx={{ alignItems: "center" }}>
						<Box
							aria-hidden="true"
							sx={{
								display: "grid",
								placeItems: "center",
								width: { xs: 96, sm: 108 },
								height: { xs: 96, sm: 108 },
								borderRadius: "50%",
								color: "primary.main",
								bgcolor: "action.hover",
								border: 1,
								borderColor: "divider",
							}}
						>
							<MarkEmailReadOutlinedIcon
								sx={{ fontSize: { xs: 56, sm: 64 } }}
							/>
						</Box>

						<Box sx={{ textAlign: "center" }}>
							<Typography
								component="h2"
								variant="h6"
								sx={{ fontWeight: 700 }}
							>
								Verify your email
							</Typography>
							<Typography
								variant="body2"
								color="text.secondary"
								sx={{ mt: 0.75, overflowWrap: "anywhere" }}
							>
								We’ll send a 6-digit code to{" "}
								{user?.email ?? "your email address"}.
							</Typography>
						</Box>

						<Button
							type="button"
							variant="outlined"
							fullWidth
							startIcon={<SendOutlinedIcon />}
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
							sx={{ width: "100%" }}
						>
							<TextField
								{...register("otp")}
								label="Verification code"
								autoComplete="one-time-code"
								placeholder="000000"
								error={errors.otp?.message}
								sx={{
									"& input": {
										textAlign: "center",
										letterSpacing: "0.4em",
										fontVariantNumeric: "tabular-nums",
									},
								}}
								slotProps={{
									htmlInput: {
										inputMode: "numeric",
										maxLength: 6,
										pattern: "[0-9]*",
									},
								}}
							/>
							<Button
								type="submit"
								fullWidth
								startIcon={<VerifiedOutlinedIcon />}
								loading={
									isSubmitting || confirmMutation.isPending
								}
							>
								Verify email
							</Button>
						</Stack>

						{message && (
							<Alert severity="success" role="status" sx={{ width: "100%" }}>
								{message}
							</Alert>
						)}
						{errors.root?.server?.message && (
							<Alert severity="error" role="alert" sx={{ width: "100%" }}>
								{errors.root.server.message}
							</Alert>
						)}
					</Stack>
				</CardContent>
			</Card>
		</PageShell>
	);
}
