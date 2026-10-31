"use client";
import { useAuth } from "@/lib/auth";
import History from "./History";
import Detail from "./Detail";

export default function HistoryScreen({ id }: { id?: string }) {
  const { user } = useAuth();
  if (!user) return null;
  return id ? (
    <Detail key={`${user.id}/${id}`} userID={user.id} id={id} />
  ) : (
    <History key={user.id} userID={user.id} />
  );
}
