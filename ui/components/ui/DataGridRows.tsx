import type { Column } from "./dataGridColumns";

type Props<T> = { rows: T[]; columns: Column<T>[]; rowKey: (row: T) => string };

export default function DataGridRows<T>(props: Props<T>) {
  return (
    <>
      {props.rows.map((row) => (
        <tr key={props.rowKey(row)}>
          {props.columns.map((column) => (
            <td key={column.key} className={column.className}>
              {column.render(row)}
            </td>
          ))}
        </tr>
      ))}
    </>
  );
}
