import { useMutation } from "@tanstack/react-query";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useNavigate } from "react-router-dom";
import { Alert, Box, InputAdornment, Stack, Typography } from "@mui/material";
import EmailOutlinedIcon from "@mui/icons-material/EmailOutlined";
import LockOutlinedIcon from "@mui/icons-material/LockOutlined";
import ArrowForwardOutlinedIcon from "@mui/icons-material/ArrowForwardOutlined";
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

		try {
			await mutation.mutateAsync(email);
			cooldown.startCooldown();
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
					maxWidth: 400,
					textAlign: "center",
				}}
			>
				<Box
					aria-hidden="true"
					sx={{
						display: "grid",
						placeItems: "center",
						width: { xs: 112, sm: 128 },
						height: { xs: 112, sm: 128 },
						borderRadius: "50%",
						color: "primary.main",
						bgcolor: "action.hover",
						border: 1,
						borderColor: "divider",
						boxShadow: (theme) =>
							`0 12px 32px ${theme.palette.action.hover}`,
					}}
				>
					<LockOutlinedIcon sx={{ fontSize: { xs: 64, sm: 72 } }} />
				</Box>
				<Box>
					<Typography
						component="h1"
						variant="h5"
						sx={{ fontWeight: 700, letterSpacing: "-0.02em" }}
					>
						Forgot password?
					</Typography>
					<Typography
						color="text.secondary"
						variant="body2"
						sx={{ mt: 1, maxWidth: 340, mx: "auto" }}
					>
						Enter your email address and we’ll send you a code to reset
						your password.
					</Typography>
				</Box>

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
					autoComplete="email"
					placeholder="you@example.com"
					error={errors.email?.message}
					sx={{ textAlign: "left" }}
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
				<Typography
					variant="caption"
					color="text.secondary"
					sx={{ alignSelf: "flex-start", textAlign: "left" }}
				>
					For privacy, we use the same response whether or not an account
					exists for this email.
				</Typography>

					<Button
						type="submit"
						fullWidth
						endIcon={<ArrowForwardOutlinedIcon />}
						loading={isSubmitting || mutation.isPending}
						disabled={cooldown.secondsRemaining > 0}
					>
						{cooldown.secondsRemaining > 0
							? `Try again in ${cooldown.secondsRemaining}s`
							: "Send reset code"}
					</Button>

					{errors.root?.server?.message && (
						<Alert severity="error" role="alert" sx={{ textAlign: "left" }}>
							{errors.root.server.message}
						</Alert>
					)}
				</Stack>
			</Stack>
		</Box>
	);
}
