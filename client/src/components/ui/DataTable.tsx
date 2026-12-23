import {
	Paper,
	Table,
	TableBody,
	TableCell,
	TableContainer,
	TableHead,
	TableRow,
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

export function DataTable<T>({
	caption,
	columns,
	rows,
	getRowKey,
}: DataTableProps<T>) {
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
								<TableCell key={String(column.key)} align={column.align}>
									{column.render
										? column.render(row)
										: String(row[column.key] ?? "")}
								</TableCell>
							))}
						</TableRow>
					))}
				</TableBody>
			</Table>
		</TableContainer>
	);
}
