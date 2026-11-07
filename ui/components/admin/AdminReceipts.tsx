"use client";

import { useApi } from "@/lib/useApi";
import { useListFilters } from "@/lib/useListFilters";
import { optionalBoolean, receiptFilters } from "@/lib/adminFilters";
import GenericList from "../ui/GenericList";
import { receiptColumns } from "./receiptColumns";

export default function AdminReceipts() {
  const filters = useListFilters(receiptFilters);
  const api = useApi();
  const query = api.useQuery("get", "/admin/integrations/receipts", {
    params: {
      query: {
        page: filters.page,
        per_page: filters.perPage,
        user_id: filters.values.user_id || undefined,
        accepted: optionalBoolean(filters.values.accepted),
      },
    },
  });
  return (
    <GenericList
      title="Integration events"
      description="Strava deliveries received by Move. Accepted means queued for processing; it does not confirm a completed import."
      filters={filters}
      query={query}
      rows={query.data?.receipts ?? []}
      total={query.data?.total}
      rowKey={(row) => row.id}
      columns={receiptColumns}
      emptyMessage="No integration events found matching criteria."
    />
  );
}
