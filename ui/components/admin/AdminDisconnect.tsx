"use client";

import { useState } from "react";
import { useAdminDisconnect } from "@/lib/useAdminDisconnect";
import type { AdminConnection } from "@/lib/adminTypes";
import AdminConfirm from "./AdminConfirm";

export default function AdminDisconnect({
  connection,
}: {
  connection: AdminConnection;
}) {
  const [confirm, setConfirm] = useState(false);
  const disconnect = useAdminDisconnect(connection.user_id);
  return (
    <>
      <button
        type="button"
        className="btn btn-outline btn-error btn-xs"
        aria-label={`Disconnect Strava for ${connection.email}`}
        onClick={() => setConfirm(true)}
      >
        Disconnect
      </button>
      {confirm && (
        <AdminConfirm
          title="Disconnect Strava"
          description={`Disconnect ${connection.name} from Strava? Saved activities and already queued imports are kept.`}
          onConfirm={disconnect}
          onClose={() => setConfirm(false)}
        />
      )}
    </>
  );
}
