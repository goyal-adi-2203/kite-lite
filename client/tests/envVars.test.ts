import { afterEach, describe, expect, it, vi } from "vitest";

afterEach(() => {
	vi.unstubAllEnvs();
	vi.resetModules();
});

describe("API base URL configuration", () => {
	it.each([
		["uses the configured API URL", "https://api.example.test", "https://api.example.test"],
		["falls back when no API URL is configured", undefined, "http://localhost:8080"],
	])("%s", async (_description, configuredUrl, expectedUrl) => {
		vi.stubEnv("VITE_API_BASE_URL", configuredUrl);

		const { API_BASE_URL } = await import("../src/lib/envVars");

		expect(API_BASE_URL).toBe(expectedUrl);
	});
});
