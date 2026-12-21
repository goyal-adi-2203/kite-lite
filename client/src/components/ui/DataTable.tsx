import {
	Paper,
	Table,
	TableBody,
	TableCell,
	TableContainer,
	TableHead,
	TableRow,
} from "@mui/material";
import type { ReactNode } from "react";

type Column<T> = {
	key: keyof T;
	header: string;
	render?: (row: T) => ReactNode;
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
		<TableContainer component={Paper} variant="outlined">
			<Table aria-label={caption}>
				<caption>{caption}</caption>
				<TableHead>
					<TableRow>
						{columns.map((column) => (
							<TableCell key={String(column.key)} component="th" scope="col">
								{column.header}
							</TableCell>
						))}
					</TableRow>
				</TableHead>
				<TableBody>
					{rows.map((row) => (
						<TableRow key={getRowKey(row)} hover>
							{columns.map((column) => (
								<TableCell key={String(column.key)}>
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
