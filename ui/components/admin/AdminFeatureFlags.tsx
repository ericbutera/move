"use client";

import { useApi } from "@/lib/useApi";
import { useListFilters } from "@/lib/useListFilters";
import { flagFilters } from "@/lib/adminFilters";
import GenericList from "../ui/GenericList";
import { flagColumns } from "./flagColumns";

export default function AdminFeatureFlags() {
  const filters = useListFilters(flagFilters);
  const api = useApi();
  const query = api.useQuery("get", "/admin/feature-flags", {
    params: {
      query: {
        page: filters.page,
        per_page: filters.perPage,
        q: filters.values.q || undefined,
      },
    },
  });
  return (
    <GenericList
      title="Feature Flags"
      description="Manage existing feature flags."
      filters={filters}
      query={query}
      rows={query.data?.flags ?? []}
      total={query.data?.total}
      rowKey={(row) => row.key}
      columns={flagColumns}
      emptyMessage="No feature flags have been configured."
    />
  );
}
