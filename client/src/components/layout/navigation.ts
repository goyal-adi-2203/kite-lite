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
				label: "Trade",
				path: `/accounts/${externalId}/trade`,
				icon: "candlestick_chart",
			},
			{
				label: "Portfolio",
				path: `/accounts/${externalId}/portfolio`,
				icon: "pie_chart",
			},
			{
				label: "Orders",
				path: `/accounts/${externalId}/orders`,
				icon: "receipt_long",
			},
			{
				label: "Watchlist",
				path: `/accounts/${externalId}/watchlist`,
				icon: "bookmark",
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
