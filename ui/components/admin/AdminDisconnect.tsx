"use client";

import { useState } from "react";
import { useAdminDisconnect } from "@/lib/useAdminDisconnect";
import type { AdminConnection } from "@/lib/adminTypes";
import ActionMenu from "../ui/ActionMenu";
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
      <ActionMenu label={`Open actions for ${connection.email}`}>
        <li>
          <button
            type="button"
            className="text-error"
            onClick={() => setConfirm(true)}
          >
            Disconnect Strava
          </button>
        </li>
      </ActionMenu>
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
