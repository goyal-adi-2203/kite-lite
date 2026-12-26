import { z } from "zod";

const emailSchema = z
	.string()
	.trim()
	.pipe(z.email("Enter a valid email address."))
	.transform((email) => email.toLowerCase());

const otpSchema = z
	.string()
	.trim()
	.regex(/^\d{6}$/, "Enter the 6-digit code.");

export const passwordResetRequestSchema = z.object({
	email: emailSchema,
});

export type PasswordResetRequestValues = z.infer<
	typeof passwordResetRequestSchema
>;

export const passwordResetConfirmSchema = z
	.object({
		email: emailSchema,
		otp: otpSchema,
		newPassword: z
			.string()
			.min(12, "Password must be at least 12 characters."),
		confirmPassword: z.string().min(1, "Confirm your passoword."),
	})
	.refine((values) => values.newPassword === values.confirmPassword, {
		path: ["confirmPassword"],
		message: "Passwords do not match",
	});

export type PasswordResetConfirmValues = z.infer<typeof passwordResetConfirmSchema>;
export const emailVerificationSchema = z.object({ otp: otpSchema });
export type EmailVerificationValues = z.infer<typeof emailVerificationSchema>;
