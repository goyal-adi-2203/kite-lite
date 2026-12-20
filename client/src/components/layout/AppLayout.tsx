import { Outlet } from "react-router-dom";

export default function AppLayout() {
  return (
		<div className="min-h-screen">
			<header className="border-b px-4 py-3">Kite Lite</header>

			<aside className="hidden md:block">Navigation</aside>

			<main>
				<Outlet />
			</main>

			<nav className="md:hidden">
				Dashboard · Accounts · Trade · Profile
			</nav>
		</div>
  );
};
