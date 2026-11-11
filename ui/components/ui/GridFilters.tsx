import type { ReactNode } from "react";
import { classNames } from "@/lib/classNames";
type Props = {
  children: ReactNode;
  onSearch: () => void;
  onClear: () => void;
  layout?: "inline" | "responsive" | "columns" | "compact";
};
const layouts = {
  compact: {
    form: "flex-col items-stretch",
    fields:
      "grid min-w-0 grid-cols-1 items-end gap-x-4 gap-y-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]",
    actions: "self-end",
  },
  inline: {
    form: "flex-wrap items-center",
    fields: "flex flex-1 flex-wrap items-center justify-end gap-2",
    actions: "",
  },
  responsive: {
    form: "flex-col items-stretch sm:flex-row sm:items-end",
    fields:
      "flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-end sm:justify-end",
    actions: "self-end",
  },
  columns: {
    form: "flex-col items-stretch",
    fields: "grid min-w-0 grid-cols-1 items-end gap-x-4 gap-y-3 md:grid-cols-3",
    actions: "self-end",
  },
};
export default function GridFilters({
  children,
  onSearch,
  onClear,
  layout = "inline",
}: Props) {
  const classes = layouts[layout];
  return (
    <form
      className={classNames(
        "flex w-full justify-end gap-2 rounded-lg bg-base-200/50 p-2",
        classes.form,
      )}
      onSubmit={(event) => {
        event.preventDefault();
        onSearch();
      }}
    >
      <div className={classes.fields}>{children}</div>
      <div className={classNames("join", classes.actions)}>
        <button type="submit" className="btn btn-neutral btn-sm join-item">
          Search
        </button>
        <button
          type="button"
          className="btn btn-ghost btn-sm join-item border border-base-300"
          onClick={onClear}
        >
          Clear
        </button>
      </div>
    </form>
  );
}
