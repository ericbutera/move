"use client";
import YearFilterChoices from "./YearFilterChoices";
type Props = {
  value: string;
  select: (year: string) => void;
  apply: (year: string) => void;
};
export default function YearFilterForm({ value, select, apply }: Props) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        apply(value);
        event.currentTarget.closest<HTMLElement>("[popover]")?.hidePopover();
      }}
    >
      <YearFilterChoices value={value} select={select} />
      <div className="mt-3 flex justify-end gap-2 border-t border-base-300 pt-3">
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={(event) => {
            select("");
            apply("");
            event.currentTarget
              .closest<HTMLElement>("[popover]")
              ?.hidePopover();
          }}
        >
          Clear
        </button>
        <button type="submit" className="btn btn-primary btn-sm">
          Apply
        </button>
      </div>
    </form>
  );
}
