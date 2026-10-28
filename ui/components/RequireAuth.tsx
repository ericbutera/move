"use client";

import type { ReactNode } from "react";
import { useAuth } from "../lib/auth";
import AuthRequiredCard from "./AuthRequiredCard";
import LoadingCard from "./ui/LoadingCard";

export default function RequireAuth({ children }: { children: ReactNode }) {
  const { user, isLoading } = useAuth();
  if (isLoading) return <LoadingCard />;
  if (!user) return <AuthRequiredCard />;
  return children;
}
