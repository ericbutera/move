"use client";

import { useMemo } from "react";
import { apiClient } from "./apiClient";
import { useConfig } from "./config-context";

export function useApi() {
  const { API_URL } = useConfig();
  return useMemo(() => apiClient(API_URL), [API_URL]);
}
