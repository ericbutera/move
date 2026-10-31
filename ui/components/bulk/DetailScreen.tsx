"use client";
import { useAuth } from "@/lib/auth";
import Detail from "./Detail";

export default function DetailScreen({ id }: { id: string }) {
  const { user } = useAuth();
  return user ? (
    <Detail key={`${user.id}/${id}`} owner={user.id} id={id} />
  ) : null;
}
