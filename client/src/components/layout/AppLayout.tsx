import { NavLink, Outlet } from "react-router-dom";
import { navigationItems } from "./navigation";
import AccountSelector from "../account/AccountSelector";

export default function AppLayout() {
	return (
		<div className="min-h-screen">
			<header className="border-b px-4 py-3">
				<div className="flex items-center justify-between">
					<span className="font-semibold">Kite Lite</span>
					<div className="hidden md:block">
						<AccountSelector/>

						<button type="button" className="border px-3 py-2">
							Theme
						</button>
					</div>
				</div>
			</header>

			<div className="md:flex">
				<aside className="hidden w-60 border-r md:block">
					<nav className="space-y-1 p-3">
						{navigationItems.map((v) => {
							return (
								<NavLink
									key={v.path}
									to={v.path}
									className={({ isActive }) =>
										isActive
											? "block border px-3 py-2"
											: "block px-3 py-2"
									}
								>
									{v.label}
								</NavLink>
							);
						})}
					</nav>
				</aside>
			</div>

			<main className="min-w-0 flex-1 pb-16 md:pb-0">
				<Outlet />
			</main>

			<nav className="fixed bottom-0 left-0 right-0 grid grid-cols-4 border-t md:hidden">
				{navigationItems.map((v) => {
                    return (
						<NavLink
							key={v.path}
							to={v.path}
							className="px-2 py-3 text-center"
						>
                            {v.label}
                        </NavLink>
					);
                })}
			</nav>
		</div>
	);
}
