import { Box, Stack, Typography } from "@mui/material";
import type { ReactNode } from "react";

export function AccountDetail({
	icon,
	label,
	value,
}: {
	icon: ReactNode;
	label: string;
	value: string;
}) {
	return (
		<Stack direction="row" spacing={1.5} sx={{ minWidth: 0 }}>
			<Box
				sx={{
					display: "grid",
					placeItems: "center",
					width: 40,
					height: 40,
					flexShrink: 0,
					borderRadius: 2,
					color: "primary.main",
					bgcolor: "action.hover",
				}}
			>
				{icon}
			</Box>
			<Box sx={{ minWidth: 0 }}>
				<Typography variant="body2" color="text.secondary">
					{label}
				</Typography>
				<Typography
					sx={{ mt: 0.25, fontWeight: 600, overflowWrap: "anywhere" }}
				>
					{value}
				</Typography>
			</Box>
		</Stack>
	);
}
