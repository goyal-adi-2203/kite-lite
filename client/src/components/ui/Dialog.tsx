import {
	Dialog as MuiDialog,
	DialogActions,
	DialogContent,
	DialogTitle,
	Drawer,
	Box,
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
							overflowY: "auto",
							border: 1,
							borderColor: "divider",
							borderBottom: 0,
							borderTopLeftRadius: 3,
							borderTopRightRadius: 3,
							bgcolor: "background.paper",
							boxShadow: 24,
							pb: "env(safe-area-inset-bottom)",
						},
					},
				}}
			>
				<Box
					aria-hidden="true"
					sx={{
						width: 32,
						height: 4,
						mx: "auto",
						mt: 1.25,
						borderRadius: 999,
						bgcolor: "text.disabled",
					}}
				/>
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
