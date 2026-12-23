import { useRef, useState } from "react";
import type {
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
	ButtonGroup,
	Stack,
	Typography,
} from "@mui/material";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";

type MarketOrderFormProps = {
	externalId: string;
};

export function MarketOrderForm({ externalId }: MarketOrderFormProps) {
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
		defaultValues: defaultOrderFormValues,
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
		<Stack spacing={2}>
			<Typography>Account: {externalId}</Typography>
			<Alert
				severity="info"
				role="note"
				sx={{
					bgcolor: "action.hover",
					color: "text.primary",
					"& .MuiAlert-icon": { color: "primary.main" },
				}}
			>
				Paper trading only. The server executes market orders at a fixed
				simulated price. No live quote is used.
			</Alert>

			{errors.root?.server?.message && (
				<Alert severity="error" role="alert">
					{errors.root.server.message}
				</Alert>
			)}

			{result && (
				<Alert severity="success" role="status">
					{result.order.side} order for {result.execution.quantity}{" "}
					units of instrument {result.order.instrument_id} filled at{" "}
					{result.execution.price} per unit (simulated).
				</Alert>
			)}

			<form
				noValidate
				onSubmit={(event) => {
					void handleSubmit(submitOrder)(event);
				}}
			>
				<Stack spacing={2}>
					<Controller
						name="side"
						control={control}
						render={({ field }) => (
							<ButtonGroup fullWidth aria-label="Order side">
								<Button
									type="button"
									color="success"
									variant={
										field.value === "BUY"
											? "contained"
											: "outlined"
									}
									aria-pressed={field.value === "BUY"}
									onClick={() => field.onChange("BUY")}
								>
									BUY
								</Button>
								<Button
									type="button"
									color="error"
									variant={
										field.value === "SELL"
											? "contained"
											: "outlined"
									}
									aria-pressed={field.value === "SELL"}
									onClick={() => field.onChange("SELL")}
								>
									SELL
								</Button>
							</ButtonGroup>
						)}
					/>

					<TextField
						{...register("instrumentId")}
						label="Instrument ID"
						error={errors.instrumentId?.message}
						slotProps={{ htmlInput: { inputMode: "numeric" } }}
					/>

					<TextField
						{...register("quantity")}
						label="Quantity"
						error={errors.quantity?.message}
						slotProps={{ htmlInput: { inputMode: "decimal" } }}
					/>

					<TextField label="Order type" value="MARKET" disabled />

					<Button
						type="submit"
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
	);
}
