"use client";

import { useContext } from "react";
import { SessionContext } from "./sessionContext";
import { AUTH_IDENTITY_PATH } from "./authRoutes";
import { useApi } from "./useApi";
import type { components } from "./openapi";

export type AuthProfile = components["schemas"]["Profile"];
export type AuthUser = AuthProfile & { id: string };
export const CURRENT_USER_QUERY_KEY = ["post", AUTH_IDENTITY_PATH] as const;

function profileUser(profile: AuthProfile) {
  return profile ? { ...profile, id: profile.pid } : null;
}

export function useAuth() {
  const hasSession = useContext(SessionContext);
  const $api = useApi();
  const response = $api.useQuery("post", AUTH_IDENTITY_PATH, undefined, {
    select: profileUser,
    enabled: hasSession,
    retry: false,
    retryOnMount: false,
    staleTime: 30 * 60 * 1000,
    gcTime: 60 * 60 * 1000,
  });
  const user = !hasSession || response.isError ? null : response.data;
  return {
    user,
    isLoading: response.isLoading,
    isError: response.isError,
    isAuthenticated: Boolean(user),
  };
}
