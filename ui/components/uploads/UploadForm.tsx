"use client";

import { useRef, useState } from "react";
import { useRecordingUpload } from "@/lib/uploads/useRecordingUpload";
import { useUploadStatus } from "@/lib/uploads/useUploadStatus";
import AppCard from "../ui/AppCard";
import UploadControls from "./UploadControls";
import ImportProgress from "./ImportProgress";

type Props = { owner: string; onAnother: () => void };

export default function UploadForm({ owner, onAnother }: Props) {
  const [file, setFile] = useState<File | null>(null);
  const permission = useRef(false);
  const processing = useUploadStatus(owner);
  const upload = useRecordingUpload(owner, processing.watch);
  const update = (allowDuplicates: boolean) => {
    if (!upload.data) return;
    permission.current = allowDuplicates;
    processing.action.mutate({ id: upload.data, allowDuplicates });
  };
  return (
    <AppCard as="section" aria-label="Upload a recording">
      <h2 className="text-xl font-semibold">Upload a recording</h2>
      <p>
        Choose a FIT, TCX or GPX recording, up to 128 MiB. Processing starts
        automatically.
      </p>
      <UploadControls file={file} onFile={setFile} upload={upload} />
      <ImportProgress
        processing={processing}
        onRetry={() => update(permission.current)}
        onAllow={() => update(true)}
      />
      {processing.status.data?.status === "imported" && (
        <button className="btn btn-outline" onClick={onAnother}>
          Upload another recording
        </button>
      )}
    </AppCard>
  );
}
