"use client";

import { useAuth } from "@/lib/auth";
import ActivityList from "./ActivityList";
import UploadPanel from "../uploads/UploadPanel";

export default function ActivityScreen() {
  const { user } = useAuth();
  if (!user) return null;
  return (
    <div key={user.id} className="flex flex-col gap-6">
      <UploadPanel owner={user.id} />
      <ActivityList owner={user.id} />
    </div>
  );
}
