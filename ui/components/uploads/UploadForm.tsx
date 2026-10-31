"use client";

import { useRef, useState } from "react";
import { useRecordingUpload } from "@/lib/uploads/useRecordingUpload";
import { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import UploadControls from "./UploadControls";
import UploadQueue from "./UploadQueue";

type Props = { userID: string; onAnother: () => void };

export default function UploadForm({ userID, onAnother }: Props) {
  const [file, setFile] = useState<File | null>(null);
  const permission = useRef(false);
  const processing = useUploadStatus(userID);
  const upload = useRecordingUpload(userID, processing.watch);
  const update = (allowDuplicates: boolean) => {
    if (!upload.data) return;
    permission.current = allowDuplicates;
    processing.action.mutate({ id: upload.data, allowDuplicates });
  };
  return (
    <section id="manual-upload" className="grid gap-6">
      <AppCard as="section" aria-label="Upload raw activity files">
        <CardHeader title="Upload raw activity files" />
        <UploadControls file={file} onFile={setFile} upload={upload} />
        <UploadQueue
          file={upload.isSuccess ? file : null}
          processing={processing}
          onRetry={() => update(permission.current)}
          onAllow={() => update(true)}
        />
        {processing.status.data?.status === "imported" && (
          <button className="btn btn-outline" onClick={onAnother}>
            Upload another activity
          </button>
        )}
      </AppCard>
    </section>
  );
}
