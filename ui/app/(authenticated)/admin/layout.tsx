import { Suspense, type ReactNode } from "react";
import { requireAdmin } from "@/lib/requireAdmin";
import AdminLayout from "@/components/admin/AdminLayout";

export default async function Layout({ children }: { children: ReactNode }) {
  await requireAdmin();
  return (
    <Suspense>
      <AdminLayout>{children}</AdminLayout>
    </Suspense>
  );
}
