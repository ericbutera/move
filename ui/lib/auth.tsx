"use client";

import { useQuery } from "@tanstack/react-query";
import { useConfig } from "./config-context";
import { AUTH_IDENTITY_PATH } from "./authRoutes";
import { fetchWithRequestContext } from "./api";

export type AuthUser = {
  id: string | number;
  email: string;
  name?: string | null;
  verified?: boolean;
  is_admin?: boolean;
};
export type AuthProfile = Omit<AuthUser, "id"> & { pid: string };
export const CURRENT_USER_QUERY_KEY = ["post", AUTH_IDENTITY_PATH] as const;

async function synchronizeIdentity(apiURL: string): Promise<AuthProfile> {
  const response = await fetchWithRequestContext(apiURL + AUTH_IDENTITY_PATH, {
    method: "POST",
  });
  return response.json() as Promise<AuthProfile>;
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
