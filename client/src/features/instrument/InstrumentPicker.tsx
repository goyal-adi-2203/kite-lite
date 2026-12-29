/* eslint-disable react-hooks/set-state-in-effect */
import { useEffect, useId, useRef, useState } from "react";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import type { Instrument } from "../../lib/api/types";
import { useDebouceValue } from "../../lib/utils/useDebouceValue";
import { useInstrumentSearch } from "./queries";
import {
	Alert,
	Box,
	CircularProgress,
	Dialog,
	DialogActions,
	DialogContent,
	DialogTitle,
	IconButton,
	InputAdornment,
	List,
	ListItemButton,
	Stack,
	Typography,
} from "@mui/material";
import { TextField } from "../../components/ui/TextField";
import { Button } from "../../components/ui/Button";
import SearchOutlinedIcon from "@mui/icons-material/SearchOutlined";
import CloseOutlinedIcon from "@mui/icons-material/CloseOutlined";
import CheckCircleOutlinedIcon from "@mui/icons-material/CheckCircleOutlined";
import SwapHorizOutlinedIcon from "@mui/icons-material/SwapHorizOutlined";

type InstrumentPickerProps = {
	value: string;
	onChange: (value: string, instrument?: Instrument) => void;
	error?: string;
	initialInstrument?: Instrument | null;
};

export default function InstrumentPicker({
	value,
	onChange,
	error,
	initialInstrument,
}: InstrumentPickerProps) {
	const inputId = useId();
	const listId = `${inputId}-options`;
	const [query, setQuery] = useState(
		initialInstrument
			? `${initialInstrument.symbol} - ${initialInstrument.name ?? initialInstrument.exchange}`
			: "",
	);
	const [selected, setSelected] = useState<Instrument | null>(
		initialInstrument ?? null,
	);
	const [dialogOpen, setDialogOpen] = useState(false);
	const [activeIndex, setActiveIndex] = useState(-1);
	const editingInDialogRef = useRef(false);
	const debouncedQuery = useDebouceValue(query, 300);
	const search = useInstrumentSearch(debouncedQuery);
	const results = search.data ?? [];
	const canSearch = debouncedQuery.trim().length >= 2;
	const hasSelectedInstrument = selected !== null && value !== "";

	useEffect(() => {
		if (value === "") {
			setSelected(null);
			setActiveIndex(-1);
			if (editingInDialogRef.current) {
				editingInDialogRef.current = false;
				return;
			}
			setQuery("");
			setDialogOpen(false);
		}
	}, [value]);

	useEffect(() => {
		if (initialInstrument && value === String(initialInstrument.id)) {
			setSelected(initialInstrument);
			setQuery(
				`${initialInstrument.symbol} - ${initialInstrument.name ?? initialInstrument.exchange}`,
			);
		}
	}, [initialInstrument, value]);

	useEffect(() => {
		if (activeIndex < 0) return;
		document
			.getElementById(`${listId}-${activeIndex}`)
			?.scrollIntoView({ block: "nearest" });
	}, [activeIndex, listId]);

	function labelFor(instrument: Instrument): string {
		return instrument.name
			? `${instrument.symbol} - ${instrument.name}`
			: `${instrument.symbol} - ${instrument.exchange}`;
	}

	function selectInstrument(instrument: Instrument): void {
		setSelected(instrument);
		setQuery(labelFor(instrument));
		setDialogOpen(false);
		setActiveIndex(-1);
		onChange(String(instrument.id), instrument);
	}

	function handleInputChange(nextQuery: string) {
		setQuery(nextQuery);
		setActiveIndex(-1);
		if (selected) {
			setSelected(null);
			editingInDialogRef.current = true;
			onChange("");
		}
	}

	function openPickerDialog() {
		setDialogOpen(true);
		setActiveIndex(-1);
	}

	function closePickerDialog() {
		setDialogOpen(false);
		setActiveIndex(-1);
	}

	function handleKeyDown(event: ReactKeyboardEvent<HTMLInputElement>): void {
		if (event.key === "Tab") {
			event.preventDefault();
			return;
		}
		if (!dialogOpen || results.length === 0) return;

		if (event.key === "ArrowDown") {
			event.preventDefault();
			setActiveIndex((index) =>
				index < 0 ? 0 : Math.min(index + 1, results.length - 1),
			);
		} else if (event.key === "ArrowUp") {
			event.preventDefault();
			setActiveIndex((index) =>
				index < 0 ? results.length - 1 : Math.max(index - 1, 0),
			);
		} else if (event.key === "Enter" && activeIndex >= 0) {
			event.preventDefault();
			selectInstrument(results[activeIndex]);
		} else if (event.key === "Escape") {
			event.preventDefault();
			closePickerDialog();
		}
	}

	return (
		<Box>
			<TextField
				id={inputId}
				label="Instrument"
				placeholder="Click to search instruments"
				value={query}
				onClick={openPickerDialog}
				onKeyDown={(event) => {
					if (event.key === "Enter" || event.key === " ") {
						event.preventDefault();
						openPickerDialog();
					}
				}}
				error={error}
				helperText={
					error ?? "Search by symbol or name (minimum 2 characters)."
				}
				fullWidth
				slotProps={{
					input: hasSelectedInstrument
						? {
								startAdornment: (
									<InputAdornment position="start">
										<CheckCircleOutlinedIcon
											fontSize="small"
											color="success"
										/>
									</InputAdornment>
								),
								endAdornment: (
									<InputAdornment position="end">
										<IconButton
											aria-label="Open instrument search"
											edge="end"
											size="small"
											onClick={openPickerDialog}
										>
											<SwapHorizOutlinedIcon fontSize="small" />
										</IconButton>
									</InputAdornment>
								),
							}
						: {
								startAdornment: (
									<InputAdornment position="start">
										<SearchOutlinedIcon
											fontSize="small"
											color="action"
										/>
									</InputAdornment>
								),
							},
					htmlInput: {
						"aria-label": "Instrument",
						role: "combobox",
						"aria-autocomplete": "list",
						"aria-expanded": dialogOpen,
						"aria-controls": dialogOpen ? listId : undefined,
						"aria-activedescendant":
							activeIndex >= 0
								? `${listId}-${activeIndex}`
								: undefined,
						readOnly: true,
						style: {
							textOverflow: "ellipsis",
							overflow: "hidden",
							whiteSpace: "nowrap",
						},
					},
				}}
			/>
			<Dialog
				open={dialogOpen}
				onClose={closePickerDialog}
				fullWidth
				maxWidth="sm"
				slotProps={{
					paper: {
						sx: {
							border: 1,
							borderColor: "divider",
							boxShadow: 24,
							overflow: "hidden",
						},
					},
				}}
			>
				<DialogTitle
					sx={{
						display: "flex",
						alignItems: "center",
						justifyContent: "space-between",
						py: 1.5,
					}}
				>
					<Stack direction="row" spacing={1} sx={{ alignItems: "center" }}>
						<SearchOutlinedIcon color="primary" />
						<Typography component="span" variant="h6" sx={{ fontWeight: 700 }}>
							Search instrument
						</Typography>
					</Stack>
					<IconButton
						aria-label="Close instrument search"
						onClick={closePickerDialog}
						size="small"
					>
						<CloseOutlinedIcon />
					</IconButton>
				</DialogTitle>
				<DialogContent sx={{ px: 2, pt: 1, pb: 1.5 }}>
					<Typography
						component="label"
						htmlFor={`${inputId}-dialog-search`}
						variant="body2"
						sx={{
							display: "block",
							mb: 1,
							fontWeight: 700,
							color: "text.primary",
						}}
					>
						Search instruments
					</Typography>
					<TextField
						autoFocus
						id={`${inputId}-dialog-search`}
						label=""
						placeholder="Symbol or company name"
						value={query}
						onChange={(event) => handleInputChange(event.target.value)}
						helperText="Search by symbol or name. Use at least 2 characters."
						fullWidth
						slotProps={{
							formHelperText: {
								sx: { mt: 0.75, mb: 0 },
							},
							input: {
								startAdornment: (
									<InputAdornment position="start">
										<SearchOutlinedIcon
											fontSize="small"
											color="action"
										/>
									</InputAdornment>
								),
							},
							htmlInput: {
								"aria-label": "Search instruments",
								role: "combobox",
								"aria-autocomplete": "list",
								"aria-expanded": true,
								"aria-controls": listId,
								onKeyDown: handleKeyDown,
								"aria-activedescendant":
									activeIndex >= 0
										? `${listId}-${activeIndex}`
										: undefined,
							},
						}}
					/>

					{query.trim().length > 0 && !canSearch && (
						<Alert severity="info" role="status" aria-live="polite">
							Type at least 2 characters to search instruments.
						</Alert>
					)}

					{canSearch && (
						<Box
							id={listId}
							role="listbox"
							aria-label="Instrument results"
							sx={{ mt: 1 }}
						>
							{search.isPending && (
								<Stack
									direction="row"
									spacing={1.5}
									sx={{
										alignItems: "center",
										justifyContent: "center",
										minHeight: 72,
									}}
									role="status"
									aria-live="polite"
								>
									<CircularProgress
										size={20}
										aria-label="Loading instruments"
									/>
									<Typography color="text.secondary">
										Searching instruments…
									</Typography>
								</Stack>
							)}

							{search.isError && (
								<Alert severity="error" role="alert">
									Could not search instruments.
								</Alert>
							)}

							{!search.isPending &&
								!search.isError &&
								results.length === 0 && (
									<Alert severity="info" role="status">
										No matching instruments.
									</Alert>
								)}

							{!search.isPending &&
								!search.isError &&
								results.length > 0 && (
									<List>
										{results.map((ins, idx) => (
											<ListItemButton
												id={`${listId}-${idx}`}
												key={ins.id}
												role="option"
												tabIndex={-1}
												selected={activeIndex === idx}
												aria-selected={activeIndex === idx}
												sx={{
													borderRadius: 1.5,
													mb: 0.5,
													px: 1.5,
													py: 1.25,
													"&.Mui-selected": {
														bgcolor: "action.selected",
													},
													"&.Mui-selected:hover": {
														bgcolor: "action.selected",
													},
												}}
												onMouseEnter={() =>
													setActiveIndex(idx)
												}
												onClick={() =>
													selectInstrument(ins)
												}
											>
												<Stack spacing={0.25} sx={{ minWidth: 0 }}>
													<Typography
														component="span"
														sx={{
															fontWeight: 700,
															letterSpacing: "0.02em",
														}}
													>
														{ins.symbol}
													</Typography>
													<Typography
														component="span"
														variant="body2"
														color="text.secondary"
														sx={{
															overflowWrap: "anywhere",
														}}
													>
														{ins.name ?? ins.exchange}
														{" · "}
														{ins.exchange}
														{" · "}
														{ins.currency}
													</Typography>
												</Stack>
											</ListItemButton>
										))}
									</List>
								)}
						</Box>
					)}
				</DialogContent>
				<DialogActions sx={{ px: 2, pb: 2 }}>
					<Button
						variant="text"
						color="inherit"
						onClick={closePickerDialog}
					>
						Close
					</Button>
				</DialogActions>
			</Dialog>
		</Box>
	);
}
