import { useState } from "react";
import { Link as RouterLink } from "react-router-dom";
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


export default function SignInPage() {
	const [submissionMessage, setSubmissionMessage] = useState("");
	const {
		register,
		handleSubmit,
		formState: { errors, isSubmitting },
	} = useForm<SignInFormValues>({
		resolver: zodResolver(signInSchema),
		defaultValues: {
			email: "",
			password: "",
		},
	});

	const onSubmit = handleSubmit(() => {
		setSubmissionMessage(
			"Form validation passed. Sign-in is not connected yet.",
		);
	});

	return (
		<PageShell title="Sign In">
			<Stack
				component="form"
				onSubmit={onSubmit}
				noValidate
				spacing={2}
				sx={{ mt: 3, maxWidth: 420 }}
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
				<Box
					sx={{
						display: "flex",
						justifyContent: "space-between",
						gap: 2,
						flexWrap: "wrap",
					}}
				>
					<MuiLink component={RouterLink} to="/forgot-password">
						Forgot password?
					</MuiLink>
					<MuiLink component={RouterLink} to="/signup">
						Create account
					</MuiLink>
				</Box>
				{submissionMessage && (
					<Alert severity="info" role="status">
						{submissionMessage}
					</Alert>
				)}
			</Stack>
		</PageShell>
	);
}
