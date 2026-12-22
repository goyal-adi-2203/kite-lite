import { Link as RouterLink, useLocation, useNavigate } from "react-router-dom";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Alert, Box, Link as MuiLink, Stack } from "@mui/material";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";
import {
	signInSchema,
	type SignInFormValues,
} from "../../lib/validations/auth";
import { useAuth } from "../../lib/auth/useAuth";
import { getAuthFormError } from "../../lib/auth/formErrors";

export default function SignInPage() {
	const {
		register,
		handleSubmit,
		clearErrors,
		setError,
		formState: { errors, isSubmitting },
	} = useForm<SignInFormValues>({
		resolver: zodResolver(signInSchema),
		defaultValues: {
			email: "",
			password: "",
		},
	});

	const location = useLocation();
	const navigate = useNavigate();
	const { signIn } = useAuth();
	const navigationState = location.state as {
		from?: { pathname?: string; search?: string; hash?: string };
		message?: string;
	} | null;

	const onSubmit = handleSubmit(async (values) => {
		clearErrors("root.server");

		try {
			await signIn(values);
			const destination = navigationState?.from?.pathname
				? `${navigationState.from.pathname}${navigationState.from.search ?? ""}${navigationState.from.hash ?? ""}`
				: "/dashboard";
			navigate(destination, { replace: true });
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getAuthFormError(error, "sign-in"),
			});
		}
	});

	return (
		<PageShell
			title="Sign In"
			description="Welcome back. Sign in to continue practicing."
		>
			<Stack
				component="form"
				onSubmit={onSubmit}
				noValidate
				spacing={2}
				sx={{ mt: 3, width: "100%", minWidth: 0, maxWidth: 420 }}
			>
				<TextField
					{...register("email")}
					label="Email"
					type="email"
					autoComplete="email"
					error={errors.email?.message}
				/>
				<TextField
					{...register("password")}
					label="Password"
					type="password"
					autoComplete="current-password"
					error={errors.password?.message}
				/>
				<Button type="submit" loading={isSubmitting}>
					Sign In
				</Button>
				<Box sx={{ display: "flex", justifyContent: "flex-start" }}>
					<MuiLink component={RouterLink} to="/forgot-password">
						Forgot password?
					</MuiLink>
				</Box>
				{navigationState?.message && (
					<Alert severity="info" role="status">
						{navigationState.message}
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
