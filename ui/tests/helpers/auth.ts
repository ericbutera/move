import type { useAuth } from "@/lib/auth";
import type { SignedInUser } from "../fixtures/auth";

export function authState(
  user: SignedInUser | null,
): ReturnType<typeof useAuth> {
  const current = { user, isLoading: false, isError: false };
  return {
    ...current,
    isAuthenticated: Boolean(user),
  };
}
