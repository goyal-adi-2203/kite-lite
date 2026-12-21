import PageShell from "../PageShell";
import { useParams } from "react-router-dom";
import { useState } from "react";
import { ButtonGroup, Stack, Typography } from "@mui/material";
import { Button } from "../../components/ui/Button";
import { TextField } from "../../components/ui/TextField";

export default function TradePage() {
	const { accountId } = useParams();
	const [side, setSide] = useState<"BUY" | "SELL">("BUY");
	return (
		<PageShell title="Trade">
			<Stack spacing={2} sx={{ mt: 3, maxWidth: 480 }}>
				<Typography>Account ID: {accountId}</Typography>
				<ButtonGroup fullWidth>
					<Button
						variant={side === "BUY" ? "contained" : "outlined"}
						color="success"
						sx={{ height: 40 }}
						aria-pressed={side === "BUY"}
						onClick={() => setSide("BUY")}
					>
						BUY
					</Button>
					<Button
						variant={side === "SELL" ? "contained" : "outlined"}
						color="error"
						sx={{
							height: 40,
							...(side === "SELL" && {
								color: "#ffffff",
								bgcolor: "#c94b50",
								borderColor: "#c94b50",
								"&:hover": {
									color: "#ffffff",
									bgcolor: "#b94348",
									borderColor: "#b94348",
								},
							}),
						}}
						aria-pressed={side === "SELL"}
						onClick={() => setSide("SELL")}
					>
						SELL
					</Button>
				</ButtonGroup>
				<TextField label="Instrument ID" />
				<TextField label="Quantity" />
				<TextField label="Order type" value="MARKET" disabled />
				<Typography>Fixed simulated price: Rs100.00</Typography>
			</Stack>
		</PageShell>
	);
}
