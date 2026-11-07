import DataGrid from "./DataGrid";
import DataGridRows from "./DataGridRows";
import ApiErrorMessage from "./ApiErrorMessage";
import type { Column } from "./dataGridColumns";

export type DataGridProps<T> = {
  rows: T[];
  columns: Column<T>[];
  rowKey: (row: T) => string;
  label: string;
  pending?: boolean;
  error?: unknown;
  emptyMessage: string;
};

export default function GenericDataGrid<T>(props: DataGridProps<T>) {
  if (props.pending)
    return (
      <p className="p-6 text-sm opacity-70" role="status">
        Loading…
      </p>
    );
  if (props.error)
    return (
      <div role="alert" className="p-6 text-error">
        <ApiErrorMessage error={props.error} />
      </div>
    );
  if (!props.rows.length)
    return <p className="p-6 text-sm opacity-70">{props.emptyMessage}</p>;
  return (
    <DataGrid
      label={props.label}
      columns={props.columns.map((column) => ({
        label: column.header,
        className: column.className,
      }))}
      className="table-zebra"
    >
      <DataGridRows
        rows={props.rows}
        columns={props.columns}
        rowKey={props.rowKey}
      />
    </DataGrid>
  );
}
