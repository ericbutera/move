"use client";

import type { ReactNode } from "react";
import { useAuth } from "@/lib/auth";
import LoadingCard from "../ui/LoadingCard";
import AppCard from "../ui/AppCard";
import AdminNav from "./AdminNav";

export default function AdminLayout({ children }: { children: ReactNode }) {
  const { user, isLoading } = useAuth();
  if (isLoading) return <LoadingCard />;
  if (!user?.is_admin)
    return (
      <div className="container mx-auto p-4">
        <AppCard>
          <p role="alert">Administrator access is required.</p>
        </AppCard>
      </div>
    );
  return (
    <div className="container mx-auto grid gap-6 p-4 md:p-6">
      <div>
        <h1 className="text-2xl font-bold">Administration</h1>
        <AdminNav />
      </div>
      {children}
    </div>
  );
}
