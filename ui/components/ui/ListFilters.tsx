import type { ListFilters as Filters } from "@/lib/useListFilters";
import ListFilterField from "./ListFilterField";
import ListFilterActions from "./ListFilterActions";

type Props = { filters: Filters; pending: boolean; onRefresh: () => void };

export default function ListFilters(props: Props) {
  return (
    <form
      className="mb-4 flex w-full flex-wrap items-center justify-end gap-2 rounded-lg bg-base-200/50 p-2"
      onSubmit={(event) => {
        event.preventDefault();
        props.filters.search();
      }}
    >
      <div className="flex min-w-0 flex-1 flex-wrap justify-end gap-2">
        {props.filters.fields.map((field) => (
          <ListFilterField
            key={field.key}
            field={field}
            value={props.filters.draft[field.key]}
            onChange={(value) => props.filters.change(field.key, value)}
          />
        ))}
      </div>
      <ListFilterActions
        pending={props.pending}
        onClear={props.filters.clear}
        onRefresh={props.onRefresh}
      />
    </form>
  );
}
