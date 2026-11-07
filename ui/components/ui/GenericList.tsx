import type { DataGridProps } from "./GenericDataGrid";
import type { ListFilters as Filters } from "@/lib/useListFilters";
import DataGrid from "./GenericDataGrid";
import ListCard from "./ListCard";
import ListFilters from "./ListFilters";
import Pagination from "./Pagination";

type Props<T> = Omit<DataGridProps<T>, "label" | "pending" | "error"> & {
  title: string;
  description?: string;
  total?: number;
  filters: Filters;
  query: {
    isPending: boolean;
    isFetching: boolean;
    error: unknown;
    refetch: () => unknown;
  };
};

export default function GenericList<T>(props: Props<T>) {
  const { query, filters } = props;
  return (
    <ListCard title={props.title} description={props.description}>
      <ListFilters
        filters={filters}
        pending={query.isFetching}
        onRefresh={() => void query.refetch()}
      />
      <DataGrid
        {...props}
        label={props.title}
        pending={query.isPending}
        error={query.error}
      />
      <Pagination
        page={filters.page}
        perPage={filters.perPage}
        total={props.total ?? 0}
        disabled={query.isFetching}
        onPageChange={filters.navigate}
      />
    </ListCard>
  );
}
