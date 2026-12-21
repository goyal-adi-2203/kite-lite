import {
	Dialog as MuiDialog,
	DialogActions,
	DialogContent,
	DialogTitle,
	IconButton,
	Button as MuiButton,
} from "@mui/material";
import CloseIcon from "@mui/icons-material/Close";
import { useId, type ReactNode } from "react";

type DialogProps = {
	open: boolean;
	title: string;
	onClose: () => void;
	children: ReactNode;
};

export function Dialog({ open, title, onClose, children }: DialogProps) {
	const titleId = useId();

	return (
		<MuiDialog
			open={open}
			onClose={onClose}
			aria-labelledby={titleId}
			fullWidth
			maxWidth="sm"
		>
			<DialogTitle
				id={titleId}
				sx={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}
			>
				{title}
				<IconButton aria-label="Close dialog" onClick={onClose} edge="end">
					<CloseIcon />
				</IconButton>
			</DialogTitle>
			<DialogContent dividers>{children}</DialogContent>
			<DialogActions>
				<MuiButton onClick={onClose} color="inherit">
					Close
				</MuiButton>
			</DialogActions>
		</MuiDialog>
	);
}
