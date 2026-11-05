import type { ReactNode } from "react";

type Props = {
  children: ReactNode;
  onSearch: () => void;
  onClear: () => void;
};

export default function GridFilters({ children, onSearch, onClear }: Props) {
  return (
    <form
      className="flex w-full flex-wrap items-center justify-end gap-2 rounded-lg bg-base-200/50 p-2"
      onSubmit={(event) => {
        event.preventDefault();
        onSearch();
      }}
    >
      <div className="flex flex-1 flex-wrap items-center justify-end gap-2">
        {children}
      </div>
      <div className="join">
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
