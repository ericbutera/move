"use client";

import { useState } from "react";
import AppCard from "./ui/AppCard";
import CardHeader from "./ui/CardHeader";
import ManualUploadForm from "./activity-uploads/ManualUploadForm";
import UploadFeedback from "./activity-uploads/UploadFeedback";
import { useActivityUpload } from "@/lib/useActivityUpload";

export default function AddActivity() {
  const [files, setFiles] = useState<File[]>([]);
  const upload = useActivityUpload();
  return (
    <AppCard>
      <CardHeader
        title="Upload original activities"
        description="Upload FIT, TCX or GPX recordings. Follow their progress in the upload queue below."
      />
      <ManualUploadForm
        files={files}
        loading={upload.isPending}
        onFiles={setFiles}
        onUpload={() => void upload.uploadFiles(files)}
      />
      <UploadFeedback messages={upload.messages} />
    </AppCard>
  );
}
