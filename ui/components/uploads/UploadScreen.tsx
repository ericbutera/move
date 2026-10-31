"use client";

import { useAuth } from "@/lib/auth";
import UploadPanel from "./UploadPanel";

export default function UploadScreen() {
  const { user } = useAuth();
  return user ? <UploadPanel key={user.id} userID={user.id} /> : null;
}
