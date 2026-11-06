import type { ReactNode } from "react";
import { classNames } from "@/lib/classNames";
import DataGridHeader, { type DataGridColumn } from "./DataGridHeader";

type Props = {
  label: string;
  columns: (string | DataGridColumn)[];
  children: ReactNode;
  className?: string;
};

export default function DataGrid({
  label,
  columns,
  children,
  className,
}: Props) {
  return (
    <div className="min-w-0 overflow-x-auto">
      <table
        aria-label={label}
        className={classNames("table w-full", className)}
      >
        <thead>
          <tr>
            {columns.map((column) => {
              const heading: DataGridColumn =
                typeof column === "string" ? { label: column } : column;
              return <DataGridHeader key={heading.label} column={heading} />;
            })}
          </tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}
