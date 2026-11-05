import type { ReactNode } from "react";
import { classNames } from "@/lib/classNames";

type Props = {
  label: string;
  columns: string[];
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
            {columns.map((column) => (
              <th scope="col" key={column}>
                {column}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}
