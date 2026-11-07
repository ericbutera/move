"use client";

import { useState } from "react";
import type { AdminActivity } from "@/lib/adminTypes";
import {
  useAdminActivityActions,
  adminActivityActions,
  type ActivityAction,
} from "@/lib/useAdminActivityActions";
import AdminActivityDetails from "./AdminActivityDetails";
import AdminConfirm from "./AdminConfirm";
import AdminActivityMenu from "./AdminActivityMenu";

export default function AdminActivityActions({
  activity,
}: {
  activity: AdminActivity;
}) {
  const [details, setDetails] = useState(false);
  const [action, setAction] = useState<ActivityAction>();
  const execute = useAdminActivityActions(activity.id);
  return (
    <>
      <AdminActivityMenu
        activity={activity}
        onDetails={() => setDetails(true)}
        onAction={setAction}
      />
      {action && (
        <AdminConfirm
          {...adminActivityActions[action]}
          onConfirm={() => execute(action)}
          onClose={() => setAction(undefined)}
        />
      )}
      {details && (
        <AdminActivityDetails
          activity={activity}
          onClose={() => setDetails(false)}
        />
      )}
    </>
  );
}
