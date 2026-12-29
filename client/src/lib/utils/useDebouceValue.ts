import { useEffect, useState } from "react";

export function useDebouceValue<T>(value: T, delayMs: number): T {
	const [deboucedValue, setDeboucedValue] = useState(value);

	useEffect(() => {
		const timeout = window.setTimeout(() => {
			setDeboucedValue(value);
		}, delayMs);
		return () => window.clearTimeout(timeout);
	}, [value, delayMs]);

	return deboucedValue;
}
