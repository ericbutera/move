"use client";

import { useUploadForm } from "@/lib/uploads/useUploadForm";
import AppCard from "../ui/AppCard";
import CardHeader from "../ui/CardHeader";
import UploadControls from "./UploadControls";
import UploadQueue from "./UploadQueue";

type Props = { userID: string; onAnother: () => void };

export default function UploadForm({ userID, onAnother }: Props) {
  const { file, setFile, processing, upload, retry } = useUploadForm(userID);
  return (
    <AppCard as="section" aria-label="Upload activities">
      <CardHeader title="Single activity upload" />
      <UploadControls file={file} onFile={setFile} upload={upload} />
      <UploadQueue
        file={upload.isSuccess ? file : null}
        processing={processing}
        onRetry={retry}
      />
      {["imported", "ignored"].includes(
        processing.status.data?.status ?? "",
      ) && (
        <button className="btn btn-outline" onClick={onAnother}>
          Upload another file
        </button>
      )}
    </AppCard>
  );
}
