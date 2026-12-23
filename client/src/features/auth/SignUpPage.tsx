import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useNavigate } from "react-router-dom";
import { Alert, Stack } from "@mui/material";
import PageShell from "../PageShell";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";
import {
	signUpSchema,
	type SignUpFormValues,
} from "../../lib/validations/auth";
import { useAuth } from "../../lib/auth/useAuth";
import { getAuthFormError } from "../../lib/auth/formErrors";

export default function SignUpPage() {
	const navigate = useNavigate();
	const { signUp } = useAuth();
	const {
		register,
		handleSubmit,
		clearErrors,
		setError,
		formState: { errors, isSubmitting },
	} = useForm<SignUpFormValues>({
		resolver: zodResolver(signUpSchema),
		defaultValues: {
			email: "",
			password: "",
			confirmPassword: "",
		},
	});

	const onSubmit = handleSubmit(async ({ email, password }) => {
		clearErrors("root.server");

		try {
			await signUp({ email, password });
			navigate("/signin", {
				replace: true,
				state: { message: "Account created. Sign in to continue." },
			});
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getAuthFormError(error, "sign-up"),
			});
		}
	});

	return (
		<PageShell
			title="Create your account"
			description="Start practicing with simulated trades and virtual funds."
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
					autoComplete="new-password"
					error={errors.password?.message}
				/>
				<TextField
					{...register("confirmPassword")}
					label="Confirm password"
					type="password"
					autoComplete="new-password"
					error={errors.confirmPassword?.message}
				/>
				<Button type="submit" loading={isSubmitting}>
					Create account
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
