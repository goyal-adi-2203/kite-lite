import { z } from "zod";

export const orderFormSchema = z.object({
	instrumentId: z
		.string()
		.trim()
		.min(1, "Enter an instrument ID.")
		.regex(/^[1-9]\d*$/, "Instrument ID must be a positive whole number.")
		.refine(
			(value) => Number.isSafeInteger(Number(value)),
			"Instrument ID is too large.",
		),
	side: z.enum(["BUY", "SELL"]),
	quantity: z
		.string()
		.trim()
		.regex(/^(?:0|[1-9]\d*)(?:\.\d+)?$/, "Enter a valid decimal quantity.")
		.refine(
			(value) => /[1-9]/.test(value),
			"Quantity must be greater than zero.",
		),
});

export type OrderFormValues = z.infer<typeof orderFormSchema>;

export const defaultOrderFormValues: OrderFormValues = {
	instrumentId: "",
	side: "BUY",
	quantity: "",
};
