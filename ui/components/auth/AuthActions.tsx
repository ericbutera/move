"use client";

import { useAuth } from "@/lib/auth";
import { GATEWAY_LOGIN_PATH, GATEWAY_LOGOUT_PATH } from "@/lib/authRoutes";

export default function AuthActions() {
  const { user, isLoading } = useAuth();
  if (isLoading) return null;
  if (!user)
    return (
      <a href={GATEWAY_LOGIN_PATH} className="btn btn-primary btn-sm">
        Sign in
      </a>
    );
  return (
    <>
      <span className="hidden text-sm sm:inline">
        {user.name ?? user.email}
      </span>
      <a className="btn btn-ghost btn-sm" href={GATEWAY_LOGOUT_PATH}>
        Sign out
      </a>
    </>
  );
}
