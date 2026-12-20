export type NavigationItem = {
    label: string
    path: string
    icon: React.ReactNode
}


export function getNavigationItems(accountId: string) {
    return [
		{ label: "Dashboard", path: "/dashboard", icon: "dashboard" },
		{ label: "Accounts", path: `/accounts/${accountId}`, icon: "account_balance_wallet" },
		{ label: "Trade", path: `/accounts/${accountId}/trade`, icon: "candlestick_chart" },
		{ label: "Portfolio", path: `/accounts/${accountId}/portfolio`, icon: "pie_chart" },
		{ label: "Profile", path: "/profile", icon: "person" },
	];
}