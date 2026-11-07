"use client";

import { useApi } from "@/lib/useApi";
import { useListFilters } from "@/lib/useListFilters";
import { optionalBoolean, userFilters } from "@/lib/adminFilters";
import GenericList from "../ui/GenericList";
import { userColumns } from "./userColumns";

export default function AdminUsers() {
  const filters = useListFilters(userFilters);
  const api = useApi();
  const query = api.useQuery("get", "/admin/users", {
    params: {
      query: {
        page: filters.page,
        per_page: filters.perPage,
        q: filters.values.q || undefined,
        disabled: optionalBoolean(filters.values.disabled),
      },
    },
  });
  return (
    <GenericList
      title="Users"
      filters={filters}
      query={query}
      rows={query.data?.users ?? []}
      total={query.data?.total}
      rowKey={(row) => row.id}
      columns={userColumns}
      emptyMessage="No users found matching criteria."
    />
  );
}
