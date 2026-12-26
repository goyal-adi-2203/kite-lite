import {
	Box,
	Card,
	CardContent,
	Paper,
	Stack,
	Table,
	TableBody,
	TableCell,
	TableContainer,
	TableHead,
	TableRow,
	Typography,
	useMediaQuery,
} from "@mui/material";
import type { TableCellProps } from "@mui/material/TableCell";
import type { ReactNode } from "react";

type Column<T> = {
	key: keyof T;
	header: string;
	render?: (row: T) => ReactNode;
	align?: TableCellProps["align"];
};

type DataTableProps<T> = {
	caption: string;
	columns: Column<T>[];
	rows: T[];
	getRowKey: (row: T) => string | number;
};

function renderCell<T>(row: T, column: Column<T>): ReactNode {
	if (column.render) {
		return column.render(row);
	}

	return String(row[column.key] ?? "");
}

export function DataTable<T>({
	caption,
	columns,
	rows,
	getRowKey,
}: DataTableProps<T>) {
	const isMobile = useMediaQuery("(max-width: 639.95px)", { noSsr: true });

	if (isMobile) {
		const [titleColumn, ...detailColumns] = columns;

		return (
			<Stack
				component="ul"
				aria-label={caption}
				spacing={1.5}
				sx={{ listStyle: "none", p: 0, m: 0 }}
			>
				{rows.map((row) => (
					<Card
						component="li"
						key={getRowKey(row)}
						variant="outlined"
						sx={{
							borderLeftWidth: 3,
							borderLeftColor: "primary.main",
						}}
					>
						<CardContent>
							<Typography
								component="h3"
								variant="h6"
								color="primary.main"
								sx={{ fontWeight: 700 }}
							>
								{titleColumn
									? renderCell(row, titleColumn)
									: getRowKey(row)}
							</Typography>
							<Box
								component="dl"
								sx={{
									display: "grid",
									gridTemplateColumns: "minmax(0, 1fr)",
									gap: 1.25,
									m: 0,
									mt: 2,
								}}
							>
								{detailColumns.map((column) => (
									<Box
										component="div"
										key={String(column.key)}
										sx={{
											display: "flex",
											justifyContent: "space-between",
											gap: 2,
											borderRadius: 1,
											bgcolor: "action.hover",
											px: 1,
											py: 0.5,
										}}
									>
										<Typography
											component="dt"
											variant="body2"
											sx={{
												color: "grey",
												fontWeight: 600,
											}}
										>
											{column.header}
										</Typography>
										<Typography
											component="dd"
											sx={{
												m: 0,
												textAlign: "right",
                                                fontWeight: 100,
												overflowWrap: "anywhere",
											}}
										>
											{renderCell(row, column)}
										</Typography>
									</Box>
								))}
							</Box>
						</CardContent>
					</Card>
				))}
			</Stack>
		);
	}

	return (
		<TableContainer
			component={Paper}
			variant="outlined"
			sx={{ borderRadius: 2 }}
		>
			<Table
				aria-label={caption}
				sx={{
					minWidth: 520,
					"& caption": {
						position: "absolute",
						width: 1,
						height: 1,
						padding: 0,
						margin: -1,
						overflow: "hidden",
						clip: "rect(0, 0, 0, 0)",
						whiteSpace: "nowrap",
						border: 0,
					},
				}}
			>
				<caption>{caption}</caption>
				<TableHead>
					<TableRow>
						{columns.map((column) => (
							<TableCell
								key={String(column.key)}
								component="th"
								scope="col"
								align={column.align}
							>
								{column.header}
							</TableCell>
						))}
					</TableRow>
				</TableHead>
				<TableBody>
					{rows.map((row) => (
						<TableRow key={getRowKey(row)} hover>
							{columns.map((column) => (
								<TableCell
									key={String(column.key)}
									align={column.align}
								>
									{renderCell(row, column)}
								</TableCell>
							))}
						</TableRow>
					))}
				</TableBody>
			</Table>
		</TableContainer>
	);
}
