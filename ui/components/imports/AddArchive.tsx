"use client";

import { useState } from "react";
import CardHeader from "@/components/ui/CardHeader";
import TransferControls from "./TransferControls";
import ArchivePicker from "./ArchivePicker";
import { useArchiveUpload } from "@/lib/useArchiveUpload";
import type { components } from "@/lib/openapi";

type Provider = components["schemas"]["ArchiveStatus"]["provider"];

export default function AddArchive() {
  const [file, setFile] = useState<File | null>(null);
  const [provider, setProvider] = useState<Provider>("garmin");
  const upload = useArchiveUpload();
  return (
    <form
      className="card bg-base-100 shadow-sm"
      onSubmit={(event) => {
        event.preventDefault();
        if (file) upload.upload(file, provider);
      }}
    >
      <div className="card-body gap-4">
        <CardHeader
          title="Import activity history"
          description="Choose a Strava account export, Garmin account export, or Garmin UploadedFiles ZIP. Garmin imports native recording values; names edited in Garmin are not restored yet."
        />
        <ArchivePicker
          disabled={upload.isPending}
          onFile={setFile}
          onProvider={setProvider}
        />
        <TransferControls transfer={upload} disabled={!file} />
      </div>
    </form>
  );
}
