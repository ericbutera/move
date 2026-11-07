"use client";

import { useApi } from "@/lib/useApi";
import { useListFilters } from "@/lib/useListFilters";
import { connectionFilters } from "@/lib/adminFilters";
import GenericList from "../ui/GenericList";
import { connectionColumns } from "./connectionColumns";

export default function AdminConnections() {
  const filters = useListFilters(connectionFilters);
  const api = useApi();
  const query = api.useQuery("get", "/admin/integrations/strava/users", {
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
      title="Connected Strava users"
      description="Disconnecting stops future synchronization and preserves saved activities."
      filters={filters}
      query={query}
      rows={query.data?.connections ?? []}
      total={query.data?.total}
      rowKey={(row) => row.id}
      columns={connectionColumns}
      emptyMessage="No connected Strava users found."
    />
  );
}
