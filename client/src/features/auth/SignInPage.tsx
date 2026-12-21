import { useState } from "react";
import { Link } from "react-router-dom";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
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
			<form onSubmit={onSubmit} noValidate>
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
				<p>
					<Link to="/forgot-password">Forgot password?</Link>
				</p>
				<p>
					<Link to="/signup">Create account</Link>
				</p>
				{submissionMessage && <p role="status">{submissionMessage}</p>}
			</form>
		</PageShell>
	);
}
