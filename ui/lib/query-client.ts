"use client";

import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";
import { showApiErrorToast, showQueryError } from "./queryNotifications";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 1,
      staleTime: 5 * 60 * 1000,
    },
  },
  queryCache: new QueryCache({ onError: showQueryError }),
  mutationCache: new MutationCache({ onError: showApiErrorToast }),
});
