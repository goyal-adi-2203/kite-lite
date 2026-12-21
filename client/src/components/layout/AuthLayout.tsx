import { Outlet } from "react-router-dom";
import { Box, Paper } from "@mui/material";

export default function AuthLayout() {
	return (
		<Box
			component="main"
			sx={{
				display: "grid",
				minHeight: "100vh",
				placeItems: "center",
				p: 2,
				bgcolor: "background.default",
			}}
		>
			<Paper
				variant="outlined"
				sx={{
					width: "100%",
					maxWidth: 480,
					p: { xs: 2, sm: 4 },
					bgcolor: "background.paper",
				}}
			>
				<Outlet />
			</Paper>
		</Box>
	);
}