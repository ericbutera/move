"use client";

import { useState } from "react";
import UploadForm from "./UploadForm";

export default function UploadPanel({ userID }: { userID: string }) {
  const [attempt, setAttempt] = useState(0);
  return (
    <UploadForm
      key={attempt}
      userID={userID}
      onAnother={() => setAttempt((value) => value + 1)}
    />
  );
}
