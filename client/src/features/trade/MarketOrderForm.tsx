import { useRef, useState } from "react";
import type {
	Instrument,
	PlaceMarketOrderRequest,
	PlaceMarketOrderResponse,
} from "../../lib/api/types";
import { usePlaceMarketOrder } from "./queries";
import { Controller, useForm, useWatch } from "react-hook-form";
import {
	defaultOrderFormValues,
	orderFormSchema,
	type OrderFormValues,
} from "./tradeSchema";
import { zodResolver } from "@hookform/resolvers/zod";
import { getOrderErrorMessage } from "./tradeErrors";
import {
	Alert,
	Box,
	ButtonGroup,
	Card,
	CardContent,
	Chip,
	Divider,
	Stack,
	Typography,
} from "@mui/material";
import AccountBalanceWalletOutlinedIcon from "@mui/icons-material/AccountBalanceWalletOutlined";
import ShowChartOutlinedIcon from "@mui/icons-material/ShowChartOutlined";
import ShoppingCartOutlinedIcon from "@mui/icons-material/ShoppingCartOutlined";
import TrendingDownOutlinedIcon from "@mui/icons-material/TrendingDownOutlined";
import TrendingUpOutlinedIcon from "@mui/icons-material/TrendingUpOutlined";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";
import InstrumentPicker from "../instrument/InstrumentPicker";

type MarketOrderFormProps = {
	externalId: string;
	initialInstrument?: Instrument | null;
};

export function MarketOrderForm({
	externalId,
	initialInstrument,
}: MarketOrderFormProps) {
	const orderMutation = usePlaceMarketOrder(externalId);
	const [result, setResult] = useState<PlaceMarketOrderResponse | null>(null);
	const lastAttempt = useRef<{
		fingerprint: string;
		clientOrderId: string;
	} | null>(null);

	const {
		control,
		register,
		handleSubmit,
		setError,
		clearErrors,
		reset,
		formState: { errors, isSubmitting },
	} = useForm<OrderFormValues>({
		resolver: zodResolver(orderFormSchema),
		defaultValues: {
			...defaultOrderFormValues,
			instrumentId: initialInstrument ? String(initialInstrument.id) : "",
		},
	});
	const selectedSide = useWatch({ control, name: "side" });

	async function submitOrder(values: OrderFormValues) {
		clearErrors("root.server");
		setResult(null);

		const bodyWithoutClientId = {
			instrument_id: Number(values.instrumentId),
			side: values.side,
			order_type: "MARKET" as const,
			quantity: values.quantity,
		};

		const fingerprint = JSON.stringify({
			externalId,
			...bodyWithoutClientId,
		});

		const clientOrderId =
			lastAttempt.current?.fingerprint === fingerprint
				? lastAttempt.current.clientOrderId
				: crypto.randomUUID();

		lastAttempt.current = { fingerprint, clientOrderId };

		const request: PlaceMarketOrderRequest = {
			...bodyWithoutClientId,
			client_order_id: clientOrderId,
		};

		try {
			const response = await orderMutation.mutateAsync(request);
			lastAttempt.current = null;
			setResult(response);
			reset(defaultOrderFormValues);
		} catch (error) {
			setError("root.server", {
				type: "server",
				message: getOrderErrorMessage(error),
			});
		}
	}

	const isPending = isSubmitting || orderMutation.isPending;

	return (
		<Card variant="outlined" sx={{ mt: 3, maxWidth: 760, mx: "auto" }}>
			<CardContent sx={{ p: { xs: 2, sm: 3 } }}>
				<Stack spacing={2.5}>
					<Stack
						direction={{ xs: "column", sm: "row" }}
						spacing={1.5}
						sx={{
							alignItems: { xs: "flex-start", sm: "center" },
							justifyContent: "space-between",
						}}
					>
						<Stack
							direction="row"
							spacing={1.5}
							sx={{ alignItems: "center" }}
						>
							<Box
								sx={{
									display: "grid",
									placeItems: "center",
									width: 44,
									height: 44,
									flexShrink: 0,
									borderRadius: 2,
									color: "primary.main",
									bgcolor: "action.hover",
								}}
							>
								<ShowChartOutlinedIcon />
							</Box>
							<Box>
								<Typography
									variant="overline"
									color="text.secondary"
								>
									SIMULATED TRADING
								</Typography>
								<Typography
									variant="h6"
									sx={{ fontWeight: 650 }}
								>
									Market order
								</Typography>
							</Box>
						</Stack>
						<Chip
							icon={<AccountBalanceWalletOutlinedIcon />}
							label={externalId}
							variant="outlined"
							size="small"
							sx={{
								maxWidth: { xs: "100%", sm: "45%" },
								overflowWrap: "anywhere",
							}}
						/>
					</Stack>

					<Alert
						severity="info"
						role="note"
						sx={{
							bgcolor: "action.hover",
							color: "text.primary",
							"& .MuiAlert-icon": { color: "primary.main" },
						}}
					>
						Paper trading only. The server executes market orders at
						a fixed simulated price. No live quote is used.
					</Alert>

					{errors.root?.server?.message && (
						<Alert severity="error" role="alert">
							{errors.root.server.message}
						</Alert>
					)}

					{result && (
						<Alert severity="success" role="status">
							{result.order.side} order for{" "}
							{result.execution.quantity} units of instrument{" "}
							{result.order.instrument_id} filled at{" "}
							{result.execution.price} per unit (simulated).
						</Alert>
					)}

					<Divider />

					<form
						noValidate
						onSubmit={(event) => {
							void handleSubmit(submitOrder)(event);
						}}
					>
						<Stack spacing={2.5}>
							<Box>
								<Typography
									component="h2"
									variant="subtitle2"
									sx={{ mb: 1 }}
								>
									Order side
								</Typography>
								<Controller
									name="side"
									control={control}
									render={({ field }) => (
										<ButtonGroup
											fullWidth
											aria-label="Order side"
										>
											<Button
												type="button"
												color="success"
												startIcon={
													<TrendingUpOutlinedIcon />
												}
												variant={
													field.value === "BUY"
														? "contained"
														: "outlined"
												}
												aria-pressed={
													field.value === "BUY"
												}
												onClick={() =>
													field.onChange("BUY")
												}
											>
												BUY
											</Button>
											<Button
												type="button"
												color="error"
												startIcon={
													<TrendingDownOutlinedIcon />
												}
												variant={
													field.value === "SELL"
														? "contained"
														: "outlined"
												}
												aria-pressed={
													field.value === "SELL"
												}
												onClick={() =>
													field.onChange("SELL")
												}
											>
												SELL
											</Button>
										</ButtonGroup>
									)}
								/>
							</Box>

							<Box
								sx={{
									display: "grid",
									gridTemplateColumns: {
										xs: "minmax(0, 1fr)",
										sm: "repeat(2, minmax(0, 1fr))",
									},
									gap: 2,
								}}
							>
								<Controller
									name="instrumentId"
									control={control}
									render={({ field }) => {
										return (
											<InstrumentPicker
												value={field.value}
                                                onChange={(v) => field.onChange(v)}
                                                error={errors.instrumentId?.message}
                                                initialInstrument={initialInstrument}
											/>
										);
									}}
								/>

								<TextField
									{...register("quantity")}
									label="Quantity"
									error={errors.quantity?.message}
									helperText="Decimal quantities are supported."
									slotProps={{
										htmlInput: { inputMode: "decimal" },
									}}
								/>

								<TextField
									label="Order type"
									value="MARKET"
									disabled
									sx={{
										gridColumn: {
											xs: "auto",
											sm: "1 / -1",
										},
									}}
								/>
							</Box>

							<Button
								type="submit"
								fullWidth
								startIcon={<ShoppingCartOutlinedIcon />}
								disabled={isPending}
								aria-busy={isPending}
							>
								{isPending
									? "Placing order…"
									: `Place ${selectedSide} market order`}
							</Button>
						</Stack>
					</form>
				</Stack>
			</CardContent>
		</Card>
	);
}
