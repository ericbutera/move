"use client";

import type { ReactNode } from "react";
import { useAuth } from "@/lib/auth";
import { usePathname } from "next/navigation";
import { isPublicPage } from "@/lib/routeAccess";
import { usePrivateQueryCache } from "@/lib/usePrivateQueryCache";
import LoadingCard from "./ui/LoadingCard";

export default function UserDataBoundary({
  children,
}: {
  children: ReactNode;
}) {
  const pathname = usePathname();
  const { user, isLoading } = useAuth();
  const userID = user ? String(user.id) : null;
  const ready = usePrivateQueryCache(userID, isLoading);
  return ready || isPublicPage(pathname) ? children : <LoadingCard />;
}
