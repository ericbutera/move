import InfoTooltip from "./InfoTooltip";

export type DataGridColumn = {
  label: string;
  tip?: string;
  className?: string;
};

export default function DataGridHeader({ column }: { column: DataGridColumn }) {
  return (
    <th scope="col" className={column.className}>
      {column.tip ? (
        <span className="inline-flex items-center gap-1 whitespace-nowrap">
          {column.label}
          <InfoTooltip
            label={`${column.label} details`}
            tip={column.tip}
            icon="help"
          />
        </span>
      ) : (
        column.label
      )}
    </th>
  );
}
