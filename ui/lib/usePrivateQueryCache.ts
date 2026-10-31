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

export function usePrivateQueryCache(
  userID: string | null,
  isLoading: boolean,
) {
  const client = useQueryClient();
  const [cacheUser, setCacheUser] = useState<string | null | undefined>();
  useEffect(() => {
    if (isLoading || cacheUser === userID) return;
    let active = true;
    void client.cancelQueries(applicationQueries).then(() => {
      if (!active) return;
      client.removeQueries(applicationQueries);
      setCacheUser(userID);
    });
    return () => {
      active = false;
    };
  }, [cacheUser, client, isLoading, userID]);
  return !isLoading && cacheUser === userID;
}
