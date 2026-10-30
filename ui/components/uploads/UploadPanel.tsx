"use client";

import { useState } from "react";
import UploadForm from "./UploadForm";

export default function UploadPanel({ owner }: { owner: string }) {
  const [attempt, setAttempt] = useState(0);
  return (
    <UploadForm
      key={attempt}
      owner={owner}
      onAnother={() => setAttempt((value) => value + 1)}
    />
  );
}
