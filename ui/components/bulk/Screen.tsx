"use client";
import { useAuth } from "@/lib/auth";
import Panel from "./Panel";

export default function Screen() {
  const { user } = useAuth();
  return user ? <Panel key={user.id} owner={user.id} /> : null;
}
