"use client";

import { useAuth } from "@/lib/auth";
import ActivityList from "./ActivityList";

export default function ActivityScreen() {
  const { user } = useAuth();
  return user ? <ActivityList key={user.id} userID={user.id} /> : null;
}
