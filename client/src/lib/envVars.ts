// API BASE URL
export const API_BASE_URL =
	import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

// AUTH URLs
export const AUTH_REFRESH_URL = "/auth/refresh";
export const AUTH_PROFILE_URL = "/me";
export const AUTH_SIGNIN_URL = "/auth/signin";
export const AUTH_SIGNUP_URL = "/auth/signup";
export const AUTH_LOGOUT_URL = "/auth/logout";
export const AUTH_LOGOUT_ALL_URL = "/auth/logout-all";

export const AUTH_PASSWORD_RESET_REQUEST_URL = "/auth/password-reset/request";
export const AUTH_PASSWORD_RESET_CONFIRM_URL = "/auth/password-reset/confirm";
export const AUTH_EMAIL_VERIFICATION_REQUEST_URL = "/auth/email-verification/request";
export const AUTH_EMAIL_VERIFICATION_CONFIRM_URL = "/auth/email-verification/confirm";

// ACCOUNT URLs
export const ACCOUNTS_URL = "/accounts";

// INSTRUMENT URLs
export const INSTRUMENTS_URL = "/instruments";
