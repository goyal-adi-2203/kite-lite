import { API_BASE_URL } from "../envVars";

type HttpMethod = "GET" | "POST" | "PATCH" | "DELETE";

type ApiRequestOptions = {
	method?: HttpMethod;
	body?: unknown;
};

export class ApiError extends Error {
	status: number;

	constructor(status: number, message: string) {
		super(message);
		this.status = status;
	}
}

export async function apiRequest<T>(
	path: string,
	options: ApiRequestOptions = {},
): Promise<T> {
	const response = await fetch(`${API_BASE_URL}${path}`, {
        method: options.method ?? "GET",
        credentials: "include",
        headers: options.body ? {"Content-Type" : "application/json"} : undefined, 
        body: options.body ? JSON.stringify(options.body) : undefined,
    });

    if (!response.ok) {
        let message = "Request failed";

        try {
            const data = await response.json();
            message = typeof data?.error === "string" ? data.error : message;
        } catch { /* empty */ }

        throw new ApiError(response.status, message);
    }

    if (response.status === 204){
        return undefined as T
    }

    return response.json() as Promise<T>;
}
