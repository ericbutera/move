"use client";

import { useState } from "react";
import { useApi } from "../useApi";
import { importActive } from "./importApi";

export function useUploadHistory() {
  const [page, setPage] = useState(1);
  const $api = useApi();
  const query = $api.useQuery(
    "get",
    "/activities/import",
    { params: { query: { page, per_page: 20 } } },
    {
      refetchInterval: (q) =>
        q.state.data?.data.some(importActive) ? 2000 : false,
    },
  );
  return { page, setPage, query };
}
