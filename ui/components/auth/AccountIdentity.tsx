"use client";

import { useAuth } from "@/lib/auth";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";

export default function AccountIdentity() {
  const { user } = useAuth();
  return (
    <AppCard>
      <CardHeader
        title="Your profile"
        description="Your account details come from your sign-in provider."
      />
      <dl className="mt-4 space-y-3">
        <div>
          <dt className="text-sm text-base-content/60">Name</dt>
          <dd>{user?.name || "Not provided"}</dd>
        </div>
        <div>
          <dt className="text-sm text-base-content/60">Email</dt>
          <dd>{user?.email || "Not provided"}</dd>
        </div>
      </dl>
    </AppCard>
  );
}
