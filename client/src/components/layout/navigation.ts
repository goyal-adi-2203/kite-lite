export type NavigationItem = {
	label: string;
	path: string;
	icon: React.ReactNode;
};

export function getNavigationItems(
	externalId: string | null,
	userId: number | null,
) {
	return [
		{ label: "Dashboard", path: "/dashboard", icon: "dashboard" },
		...(externalId
			? [
			{
				label: "Accounts",
				path: `/accounts/${externalId}`,
				icon: "account_balance_wallet",
			},
			{
				label: "Trade",
				path: `/accounts/${externalId}/trade`,
				icon: "candlestick_chart",
			},
			{
				label: "Portfolio",
				path: `/accounts/${externalId}/portfolio`,
				icon: "pie_chart",
			},
			]
			: []),
		{
			label: "Profile",
			path: userId === null ? "/profile" : `/profile/${userId}`,
			icon: "person",
		},
	];
}
