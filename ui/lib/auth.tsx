"use client";

import { useQuery } from "@tanstack/react-query";
import { useConfig } from "./config-context";
import { AUTH_IDENTITY_PATH } from "./authRoutes";
import { apiClient } from "./apiClient";
import type { components } from "./openapi";

export type AuthProfile = components["schemas"]["Profile"];
export type AuthUser = AuthProfile & { id: string };
export const CURRENT_USER_QUERY_KEY = ["post", AUTH_IDENTITY_PATH] as const;

async function synchronizeIdentity(apiURL: string): Promise<AuthProfile> {
  const { data } = await apiClient(apiURL).POST("/auth/identity");
  if (!data) throw new Error("Identity response is missing.");
  return data;
}

function profileUser(profile: AuthProfile) {
  return profile ? { ...profile, id: profile.pid } : null;
}

export function useAuth() {
  const { API_URL } = useConfig();
  const response = useQuery({
    queryKey: CURRENT_USER_QUERY_KEY,
    queryFn: () => synchronizeIdentity(API_URL),
    select: profileUser,
    retry: false,
    retryOnMount: false,
    staleTime: 30 * 60 * 1000,
    gcTime: 60 * 60 * 1000,
  });
  const user = response.isError ? null : response.data;
  return {
    user,
    isLoading: response.isLoading,
    isError: response.isError,
    isAuthenticated: Boolean(user),
  };
}
