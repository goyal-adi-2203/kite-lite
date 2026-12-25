import {
	AUTH_EMAIL_VERIFICATION_CONFIRM_URL,
	AUTH_EMAIL_VERIFICATION_REQUEST_URL,
	AUTH_LOGOUT_ALL_URL,
	AUTH_LOGOUT_URL,
	AUTH_PASSWORD_RESET_CONFIRM_URL,
	AUTH_PASSWORD_RESET_REQUEST_URL,
	AUTH_PROFILE_URL,
	AUTH_SIGNIN_URL,
	AUTH_SIGNUP_URL,
} from "../envVars";
import { apiRequest } from "./client";
import {
	normalizeUser,
	type ApiResponse,
	type PublicUser,
	type PublicUserDto,
	type SignupResponse,
} from "./types";

export type Credentials = {
	email: string;
	password: string;
};

export type PasswordResetConfirmation = {
	email: string;
	otp: string;
	new_password: string;
};

export async function getMe(): Promise<PublicUser> {
	const response =
		await apiRequest<ApiResponse<PublicUserDto>>(AUTH_PROFILE_URL);
	return normalizeUser(response.data);
}

export async function signIn(input: Credentials): Promise<PublicUser> {
	const dto = await apiRequest<PublicUserDto>(AUTH_SIGNIN_URL, {
		method: "POST",
		body: input,
		retryAuth: false,
	});
	return normalizeUser(dto);
}

export async function signUp(
	input: Credentials,
): Promise<{ user: PublicUser; accountExternalId: string }> {
	const response = await apiRequest<SignupResponse>(AUTH_SIGNUP_URL, {
		method: "POST",
		body: input,
		retryAuth: false,
	});

	return {
		user: normalizeUser(response.user),
		accountExternalId: response.account_external_id,
	};
}

export async function requestPasswordReset(email: string): Promise<void> {
	await apiRequest<{ message: string }>(AUTH_PASSWORD_RESET_REQUEST_URL, {
		method: "POST",
		body: { email },
		retryAuth: false,
	});
}

export async function confirmPasswordReset(
	input: PasswordResetConfirmation,
): Promise<void> {
	await apiRequest<{ password_reset: boolean }>(
		AUTH_PASSWORD_RESET_CONFIRM_URL,
		{
			method: "POST",
			body: input,
			retryAuth: false,
		},
	);
}

export async function requestEmailVerification(): Promise<void> {
	await apiRequest<{ message: string }>(AUTH_EMAIL_VERIFICATION_REQUEST_URL, {
		method: "POST",
	});
}

export async function confirmEmailVerification(otp: string): Promise<void> {
	await apiRequest<{ email_verified: boolean }>(
		AUTH_EMAIL_VERIFICATION_CONFIRM_URL,
		{ method: "POST", body: { otp } },
	);
}

export async function logout(): Promise<void> {
	await apiRequest<void>(AUTH_LOGOUT_URL, { method: "POST" });
}

export async function logoutAll(): Promise<void> {
	await apiRequest<void>(AUTH_LOGOUT_ALL_URL, { method: "POST" });
}
