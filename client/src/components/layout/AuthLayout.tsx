import { Outlet } from "react-router-dom";

export default function AuthLayout() {
	return (
		<main className="flex min-h-screen items-center justify-center p-4">
			<div className="w-full max-w-md border p-6">
				<Outlet />
			</div>
		</main>
	);
}