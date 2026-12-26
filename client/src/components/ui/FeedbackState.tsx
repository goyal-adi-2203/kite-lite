import {
	Alert,
	Box,
	Button,
	CircularProgress,
	Typography,
} from "@mui/material";

type FeedbackStateProps =
	| { status: "loading"; message?: string }
	| { status: "empty"; message: string }
	| { status: "error"; message: string; onRetry?: () => void };

export function FeedbackState(props: FeedbackStateProps) {
	if (props.status === "loading") {
		return (
			<Box
				role="status"
				aria-live="polite"
				sx={{ display: "flex", alignItems: "center", gap: 1.5 }}
			>
				<CircularProgress size={20} aria-label="Loading" />
				<Typography>{props.message ?? "Loading…"}</Typography>
			</Box>
		);
	}

	if (props.status === "error") {
		return (
			<Alert
				severity="error"
				role="alert"
				action={
					props.onRetry ? (
						<Button color="inherit" size="small" onClick={props.onRetry}>
							Retry
						</Button>
					) : undefined
				}
			>
				{props.message}
			</Alert>
		);
	}

	return (
		<Alert
			severity="info"
			variant="outlined"
			role="status"
			aria-live="polite"
		>
			{props.message}
		</Alert>
	);
}
