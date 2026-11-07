"use client";

import { useApi } from "./useApi";
import { useCursorPagination } from "./useCursorPagination";
import type { ListFilters } from "./useListFilters";
import { workflowQuery, type WorkflowReference } from "./workflowRuns";

export function useWorkflowRuns(filters: ListFilters) {
  const navigation = useCursorPagination();
  const api = useApi();
  const query = api.useQuery("get", "/admin/workflows", {
    params: {
      query: {
        ...workflowQuery(filters.values),
        page: navigation.page,
        per_page: filters.perPage,
        cursor: navigation.cursor,
      },
    },
  });
  const indexed = query.data?.owner_filters_available ?? false;
  const displayed = {
    ...filters,
    fields: filters.fields.map((field) => ({
      ...field,
      disabled: ["user_id", "provider"].includes(field.key) && !indexed,
    })),
  };
  return { query, navigation, displayed, indexed };
}

export function useWorkflowHistory(run: WorkflowReference, open: boolean) {
  const navigation = useCursorPagination();
  const api = useApi();
  const query = api.useQuery(
    "get",
    "/admin/workflows/{workflow_id}/runs/{run_id}/history",
    {
      params: {
        path: run,
        query: {
          page: navigation.page,
          per_page: 20,
          cursor: navigation.cursor,
        },
      },
    },
    { enabled: open },
  );
  return { query, navigation };
}
