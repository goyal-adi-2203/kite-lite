import { Link as RouterLink, Outlet, useLocation } from "react-router-dom";
import {
	Box,
	Button,
	Divider,
	Link as MuiLink,
	Paper,
	Stack,
	Typography,
} from "@mui/material";
import LoginOutlinedIcon from "@mui/icons-material/LoginOutlined";
import ThemeToggle from "../ui/ThemeToggle";
import { useAppTheme } from "../../lib/theme/ThemeProvider";

export default function AuthLayout() {
	const { pathname } = useLocation();
	const { mode } = useAppTheme();
	const hasAlternateSignIn = pathname === "/signin" || pathname === "/signup";
	const accountPrompt = {
		"/signin": {
			prompt: "Don't have an account?",
			link: "Create account",
			to: "/signup",
		},
		"/signup": {
			prompt: "Already have an account?",
			link: "Sign in",
			to: "/signin",
		},
		"/forgot-password": {
			prompt: "Remembered your password?",
			link: "Sign in",
			to: "/signin",
		},
		"/reset-password": {
			prompt: "Return to sign in?",
			link: "Sign in",
			to: "/signin",
		},
		"/verify-email": {
			prompt: "Need to use another account?",
			link: "Sign in",
			to: "/signin",
		},
	}[pathname] ?? {
		prompt: "Already have an account?",
		link: "Sign in",
		to: "/signin",
	};

	return (
		<Box
			component="main"
			sx={{
				display: "grid",
				width: "100%",
				minHeight: "100vh",
				minWidth: 0,
				boxSizing: "border-box",
				placeItems: "center",
				p: { xs: 2, sm: 4, lg: 5 },
				bgcolor: "background.default",
				backgroundImage: {
					xs: `linear-gradient(135deg, ${mode === "light" ? "rgba(25, 38, 33, 0.48), rgba(25, 38, 33, 0.70)" : "rgba(14, 20, 18, 0.55), rgba(14, 20, 18, 0.78)"}), url('/signin-artwork.svg')`,
					md:
						mode === "light"
							? "radial-gradient(circle at 14% 12%, rgba(183, 151, 105, 0.12), transparent 36%), radial-gradient(circle at 88% 82%, rgba(67, 117, 103, 0.10), transparent 34%)"
							: "radial-gradient(circle at 14% 12%, rgba(183, 151, 105, 0.08), transparent 36%), radial-gradient(circle at 88% 82%, rgba(67, 117, 103, 0.12), transparent 34%)",
				},
				backgroundSize: { xs: "cover", md: "auto" },
				backgroundPosition: "center",
			}}
		>
			<Paper
				variant="outlined"
				sx={{
					width: "100%",
					minWidth: 0,
					maxWidth: 1080,
					minHeight: { md: 620 },
					display: "grid",
					gridTemplateColumns: {
						xs: "minmax(0, 1fr)",
						md: "minmax(0, 0.95fr) minmax(0, 1fr)",
					},
					p: 0,
					overflow: "hidden",
					borderRadius: 3,
					bgcolor:
						mode === "light"
							? "rgba(251, 250, 248, 0.96)"
							: "rgba(32, 34, 38, 0.96)",
					backdropFilter: "blur(12px)",
					boxShadow:
						mode === "light"
							? "0 24px 70px rgba(38, 46, 40, 0.16)"
							: "0 24px 70px rgba(0, 0, 0, 0.38)",
					transition: "transform 220ms ease, box-shadow 220ms ease",
					"&:hover": {
						transform: "translateY(-3px)",
						boxShadow:
							mode === "light"
								? "0 30px 80px rgba(38, 46, 40, 0.22)"
								: "0 30px 80px rgba(0, 0, 0, 0.48)",
					},
					"@media (prefers-reduced-motion: reduce)": {
						transition: "none",
						"&:hover": { transform: "none" },
					},
				}}
			>
				<Box
					component="section"
					aria-label="About Kite Lite"
					sx={{
						display: { xs: "none", md: "flex" },
						flexDirection: "column",
						justifyContent: "space-between",
						position: "relative",
						overflow: "hidden",
						minWidth: 0,
						p: { md: 4, lg: 5 },
						color: "#fbfaf8",
						backgroundImage: `linear-gradient(145deg, ${mode === "light" ? "rgba(23, 35, 30, 0.20), rgba(19, 29, 26, 0.60)" : "rgba(12, 19, 17, 0.42), rgba(12, 19, 17, 0.76)"}), url('/signin-artwork.svg')`,
						backgroundSize: "cover",
						backgroundPosition: "center",
					}}
				>
						<Box
							sx={{
								display: "flex",
								alignItems: "center",
								gap: 1.5,
								zIndex: 1,
							}}
						>
							<Box
								component="img"
								src="/kite-lite-mark.svg"
								alt=""
								sx={{ width: 40, height: 40 }}
							/>
							<Typography variant="h6" sx={{ fontWeight: 700 }}>
								Kite Lite
							</Typography>
						</Box>
						<Box
							sx={{
								position: "relative",
								zIndex: 1,
								maxWidth: 390,
								py: 5,
							}}
						>
							<Typography
								variant="overline"
								sx={{
									color: "#dec79f",
									letterSpacing: "0.14em",
									fontWeight: 700,
								}}
							>
								PAPER TRADING, MADE CLEAR
							</Typography>
							<Typography
								variant="h3"
								sx={{
									mt: 1,
									fontWeight: 700,
									lineHeight: 1.12,
								}}
							>
								Learn the market.
								<br />
								Practice with care.
							</Typography>
							<Typography
								sx={{
									mt: 2,
									color: "rgba(251, 250, 248, 0.82)",
									lineHeight: 1.8,
								}}
							>
								Explore simulated trades with virtual funds, in
								a calm space built for learning.
							</Typography>
						</Box>
						<Typography
							variant="body2"
							sx={{
								position: "relative",
								zIndex: 1,
								color: "rgba(251, 250, 248, 0.72)",
							}}
						>
							No broker orders. No real money at risk.
						</Typography>
				</Box>
				<Box
					component="section"
					sx={{
						position: "relative",
						display: "flex",
						alignItems: "center",
						justifyContent: "center",
						width: "100%",
						minWidth: 0,
						pt: { xs: 7, sm: 8, md: 8 },
						pb: { xs: 3, sm: 4, md: 5 },
						px: { xs: 1, sm: 3, md: 3 },
					}}
				>
					<Box
						sx={{
							position: "absolute",
							top: { xs: 1, sm: 2 },
							right: { xs: 1, sm: 2 },
							zIndex: 2,
						}}
					>
						<ThemeToggle />
					</Box>
					<Stack
						spacing={2.5}
						sx={{
							width: "100%",
							minWidth: 0,
							maxWidth: 480,
							mx: "auto",
						}}
					>
						<Outlet />
						{hasAlternateSignIn && (
							<>
								<Divider>
									<Typography variant="caption" color="text.secondary">
										OR
									</Typography>
								</Divider>
								<Button
									fullWidth
									variant="outlined"
									disabled
									startIcon={<LoginOutlinedIcon />}
								>
									Other sign-in options coming later
								</Button>
							</>
						)}
						<Box
							sx={{
								display: "flex",
								justifyContent: "center",
								alignItems: "center",
								gap: 0.75,
								flexWrap: "wrap",
							}}
						>
							<Typography variant="body2" color="text.secondary">
								{accountPrompt.prompt}
							</Typography>
							<MuiLink
								component={RouterLink}
								to={accountPrompt.to}
								underline="hover"
								sx={{ fontWeight: 600 }}
							>
								{accountPrompt.link}
							</MuiLink>
						</Box>
					</Stack>
				</Box>
			</Paper>
		</Box>
	);
}
