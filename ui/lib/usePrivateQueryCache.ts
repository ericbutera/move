"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { clearPrivateQueries } from "./privateQueryCache";

export function usePrivateQueryCache(
  userID: string | null,
  isLoading: boolean,
) {
  const client = useQueryClient();
  const [cacheUser, setCacheUser] = useState<string | null | undefined>();
  useEffect(() => {
    if (isLoading || cacheUser === userID) return;
    const controller = new AbortController();
    void clearPrivateQueries(client, controller.signal).then((cleared) => {
      if (cleared) setCacheUser(userID);
    });
    return () => controller.abort();
  }, [cacheUser, client, isLoading, userID]);
  return !isLoading && cacheUser === userID;
}
