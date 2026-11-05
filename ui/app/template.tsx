"use client";

import type { ReactNode } from "react";
import { redirect, usePathname } from "next/navigation";
import { useAuth } from "@/lib/auth";
import { isPublicPage, isRacePage } from "@/lib/routeAccess";
import Layout from "@/components/Layout";
import LoadingCard from "@/components/ui/LoadingCard";

export default function SiteTemplate({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const { isAuthenticated, isLoading } = useAuth();
  if (!isPublicPage(pathname)) {
    if (isLoading) return <LoadingCard />;
    if (!isAuthenticated) redirect("/login");
  }
  if (isRacePage(pathname)) return children;
  return <Layout>{children}</Layout>;
}
