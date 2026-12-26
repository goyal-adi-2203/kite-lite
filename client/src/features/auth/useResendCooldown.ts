import { useCallback, useEffect, useState } from "react";

function readExpiry(key: string): number | null {
	if (typeof window === "undefined") return null;

	const expiry = Number(window.sessionStorage.getItem(key));
	return Number.isFinite(expiry) && expiry > Date.now() ? expiry : null;
}

export function useResendCooldown(key: string, durationSeconds = 60) {
	const [expiry, setExpiry] = useState(() => readExpiry(key));
	const [now, setNow] = useState(() => Date.now());

	useEffect(() => {
		if (expiry === null) return;

		const timer = window.setInterval(() => {
			const currentTime = Date.now();
			setNow(currentTime);

			if (currentTime >= expiry) {
				window.sessionStorage.removeItem(key);
				setExpiry(null);
			}
		}, 1000);

		return () => window.clearInterval(timer);
	}, [expiry, key]);

	const startCooldown = useCallback(() => {
		const nextExpiry = Date.now() + durationSeconds * 1000;
		window.sessionStorage.setItem(key, String(nextExpiry));
		setNow(Date.now());
		setExpiry(nextExpiry);
	}, [durationSeconds, key]);

	return {
		secondsRemaining:
			expiry === null ? 0 : Math.max(0, Math.ceil((expiry - now) / 1000)),
		startCooldown,
	};
}
