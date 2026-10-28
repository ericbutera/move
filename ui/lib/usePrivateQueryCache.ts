"use client";

import {
  matchQuery,
  useQueryClient,
  type QueryFilters,
} from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { CURRENT_USER_QUERY_KEY } from "./auth";

const applicationQueries: QueryFilters = {
  predicate: (query) =>
    !matchQuery({ queryKey: CURRENT_USER_QUERY_KEY }, query),
};

export function usePrivateQueryCache(owner: string | null, isLoading: boolean) {
  const client = useQueryClient();
  const [cacheOwner, setCacheOwner] = useState<string | null | undefined>();
  useEffect(() => {
    if (isLoading || cacheOwner === owner) return;
    let active = true;
    void client.cancelQueries(applicationQueries).then(() => {
      if (!active) return;
      client.removeQueries(applicationQueries);
      setCacheOwner(owner);
    });
    return () => {
      active = false;
    };
  }, [cacheOwner, client, isLoading, owner]);
  return !isLoading && cacheOwner === owner;
}
