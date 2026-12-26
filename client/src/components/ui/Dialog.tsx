import {
	Dialog as MuiDialog,
	DialogActions,
	DialogContent,
	DialogTitle,
	Drawer,
	IconButton,
	Button as MuiButton,
	useMediaQuery,
} from "@mui/material";
import CloseIcon from "@mui/icons-material/Close";
import { useId, type ReactNode } from "react";

type DialogProps = {
	open: boolean;
	title: string;
	onClose: () => void;
	children: ReactNode;
};

const MOBILE_QUERY = "(max-width: 639.95px)";
const REDUCED_MOTION_QUERY = "(prefers-reduced-motion: reduce)";

export function Dialog({ open, title, onClose, children }: DialogProps) {
	const titleId = useId();
	const isMobile = useMediaQuery(MOBILE_QUERY, { noSsr: true });
	const prefersReducedMotion = useMediaQuery(REDUCED_MOTION_QUERY, {
		noSsr: true,
	});
	const transitionDuration = prefersReducedMotion ? 0 : undefined;

	const content = (
		<>
			<DialogTitle
				id={titleId}
				sx={{
					display: "flex",
					alignItems: "center",
					justifyContent: "space-between",
				}}
			>
				{title}
				<IconButton
					aria-label="Close dialog"
					onClick={onClose}
					edge="end"
				>
					<CloseIcon />
				</IconButton>
			</DialogTitle>
			<DialogContent dividers>{children}</DialogContent>
			<DialogActions>
				<MuiButton onClick={onClose} color="inherit">
					Close
				</MuiButton>
			</DialogActions>
		</>
	);

	if (isMobile) {
		return (
			<Drawer
				anchor="bottom"
				open={open}
				onClose={onClose}
				transitionDuration={transitionDuration}
				slotProps={{
					paper: {
						role: "dialog",
						"aria-modal": true,
						"aria-labelledby": titleId,
						sx: {
							maxHeight: "min(90dvh, 48rem)",
							borderTopLeftRadius: 2,
							borderTopRightRadius: 2,
						},
					},
				}}
			>
				{content}
			</Drawer>
		);
	}

	return (
		<MuiDialog
			open={open}
			onClose={onClose}
			aria-labelledby={titleId}
			fullWidth
			maxWidth="sm"
			transitionDuration={transitionDuration}
		>
			{content}
		</MuiDialog>
	);
}
