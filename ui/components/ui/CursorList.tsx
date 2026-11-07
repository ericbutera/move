import type { DataGridProps } from "./GenericDataGrid";
import type { ListFilters as Filters } from "@/lib/useListFilters";
import type { useCursorPagination } from "@/lib/useCursorPagination";
import DataGrid from "./GenericDataGrid";
import ListCard from "./ListCard";
import ListFilters from "./ListFilters";
import CursorPageControl from "./CursorPageControl";

type Props<T> = Omit<DataGridProps<T>, "label" | "pending" | "error"> & {
  title: string;
  description?: string;
  filters: Filters;
  navigation: ReturnType<typeof useCursorPagination>;
  nextCursor?: string;
  query: {
    isPending: boolean;
    isFetching: boolean;
    error: unknown;
    refetch: () => unknown;
  };
};

export default function CursorList<T>(props: Props<T>) {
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
      <CursorPageControl
        navigation={props.navigation}
        nextCursor={props.nextCursor}
        pending={query.isFetching}
      />
    </ListCard>
  );
}
