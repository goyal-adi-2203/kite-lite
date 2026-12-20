import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import AccountSelector from "../account/AccountSelector";
import { useState } from "react";
import { getNavigationItems } from "./navigation";
import { AccountIdProvider } from "../../lib/context/accountIdContext";


export default function AppLayout() {
	const [selectedAccountId, setSelectedAccountId] = useState("1");
	const navigationItems = getNavigationItems(selectedAccountId);
	const navigate = useNavigate();
	const location = useLocation();

	function handleAccountChange(accountId: string) {
		setSelectedAccountId(accountId);
		if (location.pathname.includes("/accounts/")) {
			const sections = location.pathname.split("/");
			sections[2] = accountId;
			navigate(sections.join("/"));
		}
	}

	return (
		<div className="min-h-screen">
			<header className="border-b px-4 py-3">
				<div className="flex items-center justify-between">
					<span className="font-semibold">Kite Lite</span>
					<div className="hidden md:block">
						<AccountSelector
							accountId={selectedAccountId}
							onChange={handleAccountChange}
						/>
					</div>
				</div>
			</header>

			<div className="md:flex md:min-h-[calc(100vh-57px)]">
				<aside className="hidden w-60 border-r md:block">
					<nav className="space-y-1 p-3">
						{navigationItems.map((v) => {
							return (
								<NavLink
									key={v.path}
									to={v.path}
									end
									className={({ isActive }) =>
										isActive
											? "block border-l-2 border-current px-3 py-2"
											: "block px-3 py-2"
									}
								>
									<span className="material-symbols-outlined mr-2 align-middle" aria-hidden="true">
										{v.icon}
									</span>
									<span>{v.label}</span>
								</NavLink>
							);
						})}
					</nav>
				</aside>

				<main className="min-w-0 flex-1 pb-16 md:pb-0">
					<AccountIdProvider accountId={selectedAccountId}>
						<Outlet />
					</AccountIdProvider>
				</main>
			</div>

			<nav className="fixed bottom-0 left-0 right-0 grid grid-cols-5 border-t md:hidden">
				{navigationItems.map((v) => {
					return (
						<NavLink
							key={v.path}
							to={v.path}
							end
							className={({ isActive }) =>
								isActive
									? "flex flex-col items-center justify-center border-t-2 px-1 py-2 text-center"
									: "flex flex-col items-center justify-center px-1 py-2 text-center"
							}
						>
							<span className="material-symbols-outlined" aria-hidden="true">{v.icon}</span>
							<span className="text-xs">{v.label}</span>
						</NavLink>
					);
				})}
			</nav>
		</div>
	);
}
