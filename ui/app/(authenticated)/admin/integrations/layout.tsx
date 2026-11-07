import type { ReactNode } from "react";
import IntegrationNav from "@/components/admin/IntegrationNav";

export default function Layout({ children }: { children: ReactNode }) {
  return (
    <div className="grid min-w-0 gap-4">
      <IntegrationNav />
      {children}
    </div>
  );
}
