import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useLocation, useNavigate } from "react-router-dom";
import {
	Alert,
	Box,
	InputAdornment,
	Stack,
	Typography,
} from "@mui/material";
import EmailOutlinedIcon from "@mui/icons-material/EmailOutlined";
import PasswordOutlinedIcon from "@mui/icons-material/PasswordOutlined";
import ReplayOutlinedIcon from "@mui/icons-material/ReplayOutlined";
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
		<Box
			component="section"
			sx={{
				display: "flex",
				justifyContent: "center",
				width: "100%",
				minWidth: 0,
				py: { xs: 1, sm: 2 },
			}}
		>
			<Stack
				spacing={{ xs: 2.5, sm: 3 }}
				sx={{
					alignItems: "center",
					width: "100%",
					maxWidth: 420,
					textAlign: "center",
				}}
			>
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
						boxShadow: (theme) =>
							`0 12px 32px ${theme.palette.action.hover}`,
					}}
				>
					<PasswordOutlinedIcon
						sx={{ fontSize: { xs: 56, sm: 64 } }}
					/>
				</Box>
				<Box>
					<Typography
						component="h1"
						variant="h5"
						sx={{ fontWeight: 700, letterSpacing: "-0.02em" }}
					>
						Create a new password
					</Typography>
					<Typography
						color="text.secondary"
						variant="body2"
						sx={{ mt: 1, maxWidth: 350, mx: "auto" }}
					>
						Enter the 6-digit code sent to your email, then choose a
						strong password.
					</Typography>
				</Box>

				{requestSent && (
					<Alert severity="info" role="status">
						If an account exists for that email, a reset code has
						been sent.
					</Alert>
				)}
				<Stack
					component="form"
					onSubmit={onSubmit}
					noValidate
					spacing={2}
					sx={{ width: "100%", alignItems: "stretch" }}
				>
					<TextField
						{...register("email")}
						label="Email address"
						type="email"
						placeholder="you@example.com"
						autoComplete="email"
						error={errors.email?.message}
						slotProps={{
							input: {
								startAdornment: (
									<InputAdornment position="start">
										<EmailOutlinedIcon
											fontSize="small"
											color="action"
										/>
									</InputAdornment>
								),
							},
						}}
					/>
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
						fullWidth
						loading={isSubmitting || resetMutation.isPending}
					>
						Save new password
					</Button>

					{errors.root?.server?.message && (
						<Alert
							severity="error"
							role="alert"
							sx={{ textAlign: "left" }}
						>
							{errors.root.server.message}
						</Alert>
					)}
				</Stack>
				<Button
					type="button"
					variant="text"
					color="primary"
					startIcon={<ReplayOutlinedIcon />}
					loading={resendMutation.isPending}
					disabled={cooldown.secondsRemaining > 0}
					onClick={() => void resendCode()}
					sx={{ alignSelf: "center" }}
				>
					{cooldown.secondsRemaining > 0
						? `Resend code in ${cooldown.secondsRemaining}s`
						: "Resend code"}
				</Button>

				{message && (
					<Alert severity="info" role="status" sx={{ width: "100%" }}>
						{message}
					</Alert>
				)}
			</Stack>
		</Box>
	);
}
