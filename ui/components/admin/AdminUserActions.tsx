"use client";

import { useState } from "react";
import type { AdminUser } from "@/lib/adminTypes";
import AdminUserDetails from "./AdminUserDetails";
import AdminUserEditor from "./AdminUserEditor";
import AdminUserMenu from "./AdminUserMenu";

export default function AdminUserActions({ user }: { user: AdminUser }) {
  const [view, setView] = useState<"details" | "edit">();
  const close = () => setView(undefined);
  return (
    <>
      <AdminUserMenu user={user} onSelect={setView} />
      {view === "edit" && <AdminUserEditor user={user} onClose={close} />}
      {view === "details" && <AdminUserDetails user={user} onClose={close} />}
    </>
  );
}
