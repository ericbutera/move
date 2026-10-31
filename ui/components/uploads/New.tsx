"use client";

import { useAuth } from "@/lib/auth";
import Form from "./Form";

export default function NewUpload() {
  const { user } = useAuth();
  return user ? <Form key={user.id} userID={user.id} /> : null;
}
