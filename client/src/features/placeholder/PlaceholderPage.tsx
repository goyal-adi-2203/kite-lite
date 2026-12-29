import ConstructionOutlinedIcon from "@mui/icons-material/ConstructionOutlined";
import { Alert, Box, Card, CardContent, Stack, Typography } from "@mui/material";
import PageShell from "../PageShell";

type PlaceholderPageProps = {
	title: string;
	description: string;
};

export default function PlaceholderPage({
	title,
	description,
}: PlaceholderPageProps) {
	return (
		<PageShell title={title} description={description} maxWidth={720}>
			<Card variant="outlined" sx={{ mt: 3, maxWidth: 720, mx: "auto" }}>
				<CardContent sx={{ p: { xs: 2.5, sm: 3 } }}>
					<Stack
						direction="row"
						spacing={2}
						sx={{ alignItems: "flex-start" }}
					>
						<Box
							sx={{
								display: "grid",
								placeItems: "center",
								width: 48,
								height: 48,
								flexShrink: 0,
								borderRadius: 2,
								color: "primary.main",
								bgcolor: "action.hover",
							}}
						>
							<ConstructionOutlinedIcon />
						</Box>
						<Box sx={{ minWidth: 0 }}>
							<Typography variant="h6" sx={{ fontWeight: 700 }}>
								This page is coming soon
							</Typography>
							<Alert
								severity="info"
								role="status"
								sx={{ mt: 1.5 }}
							>
								The interface is available here as a placeholder.
								Implementation is scheduled for a future phase.
							</Alert>
						</Box>
					</Stack>
				</CardContent>
			</Card>
		</PageShell>
	);
}
