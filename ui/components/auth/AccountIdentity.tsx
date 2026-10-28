"use client";

import { useAuth } from "@/lib/auth";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";

export default function AccountIdentity() {
  const { user } = useAuth();
  return (
    <AppCard>
      <CardHeader
        title="Welcome to Move"
        description="Your personal activity workspace."
      />
      <dl className="mt-4 space-y-3">
        <div>
          <dt className="text-sm text-base-content/60">Name</dt>
          <dd>{user?.name}</dd>
        </div>
        <div>
          <dt className="text-sm text-base-content/60">Email</dt>
          <dd>{user?.email}</dd>
        </div>
      </dl>
      <p className="mt-6 text-sm text-base-content/60">
        Activity import and performance screens are being rebuilt.
      </p>
    </AppCard>
  );
}
