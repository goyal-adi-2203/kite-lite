type FeedbackStateProps =
	| { status: "loading"; message?: string }
	| { status: "empty"; message: string }
	| { status: "error"; message: string; onRetry?: () => void };

export function FeedbackState(props: FeedbackStateProps) {
	if (props.status === "loading") {
		return <p role="status">{props.message ?? "Loading…"}</p>;
	}

	if (props.status === "error") {
		return (
			<div role="alert">
				<p>{props.message}</p>
				{props.onRetry && (
					<button type="button" onClick={props.onRetry}>
						Retry
					</button>
				)}
			</div>
		);
	}

	return <p>{props.message}</p>;
}
