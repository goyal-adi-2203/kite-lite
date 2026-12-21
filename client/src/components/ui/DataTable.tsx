type Column<T> = {
	key: keyof T;
	header: string;
	render?: (row: T) => React.ReactNode;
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
		<table>
			<caption>{caption}</caption>
			<thead>
				<tr>
					{columns.map((column) => (
						<th key={String(column.key)} scope="col">
							{column.header}
						</th>
					))}
				</tr>
			</thead>
			<tbody>
				{rows.map((row) => (
					<tr key={getRowKey(row)}>
						{columns.map((column) => (
							<td key={String(column.key)}>
								{column.render
									? column.render(row)
									: String(row[column.key] ?? "")}
							</td>
						))}
					</tr>
				))}
			</tbody>
		</table>
	);
}
