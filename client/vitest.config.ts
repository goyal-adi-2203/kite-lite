import { defineConfig, mergeConfig } from "vitest/config";
import viteConfig from "./vite.config.ts";

export default mergeConfig(
	viteConfig,
	defineConfig({
		test: {
			environment: "jsdom",
			include: ["tests/**/*.test.{ts,tsx}"],
			setupFiles: ["./tests/setup.ts"],
			coverage: {
				provider: "v8",
				reporter: ["text", "html"],
				include: ["src/**/*.{ts,tsx}"],
			},
		},
	}),
);
