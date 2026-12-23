import { API_BASE_URL, AUTH_REFRESH_URL } from "../envVars";

type ApiRequestOptions = {
	method?: "GET" | "POST" | "PATCH" | "DELETE";
	body?: unknown;
	retryAuth?: boolean;
};

let refreshInFlight: Promise<void> | null = null;

export class ApiError extends Error {
	status: number;

	constructor(status: number, message: string) {
		super(message);
		this.status = status;
	}
}

async function requestOnce<T>(
	path: string,
	options: ApiRequestOptions,
): Promise<T> {
	const hasBody = options.body !== undefined;

	const response = await fetch(`${API_BASE_URL}${path}`, {
		method: options.method ?? "GET",
		credentials: "include",
		headers: hasBody
			? { "Content-Type": "application/json" }
			: undefined,
		body: hasBody ? JSON.stringify(options.body) : undefined,
	});

	if (response.status === 204) return undefined as T;

	const payload: unknown = await response.json();

	if (!response.ok) {
		const message =
			typeof payload === "object" &&
			payload !== null &&
			"error" in payload &&
			typeof payload.error === "string"
				? payload.error
				: "Request failed";

		throw new ApiError(response.status, message);
	}

	return payload as T;
}

function refreshSessionOnce(): Promise<void> {
	if (!refreshInFlight) {
		refreshInFlight = requestOnce<unknown>(AUTH_REFRESH_URL, {
			method: "POST",
			retryAuth: false,
		})
			.then(() => undefined)
			.finally(() => {
				refreshInFlight = null;
			});
	}

	return refreshInFlight;
}

export async function apiRequest<T>(
	path: string,
	options: ApiRequestOptions = {},
): Promise<T> {
	try {
		return await requestOnce<T>(path, options);
	} catch (error) {
		if (
			!(error instanceof ApiError) ||
			error.status !== 401 ||
			options.retryAuth === false
		) {
			throw error;
		}

		await refreshSessionOnce();
		return requestOnce<T>(path, { ...options, retryAuth: false });
	}
}
