"use client";

import { useState } from "react";
import ActivityFilePicker from "./ActivityFilePicker";
import { useActivityUpload } from "@/lib/useActivityUpload";

export default function AddActivity() {
  const [file, setFile] = useState<File | null>(null);
  const upload = useActivityUpload();
  return (
    <form
      className="card bg-base-100 shadow-sm"
      onSubmit={(event) => {
        event.preventDefault();
        if (file) upload.mutate(file);
      }}
    >
      <div className="card-body gap-4">
        <h1 className="card-title">Add activity</h1>
        <p>Upload one supported activity file smaller than 50 MB.</p>
        <ActivityFilePicker
          disabled={upload.isPending}
          onChange={(value) => {
            setFile(value);
            upload.reset();
          }}
        />
        <button
          className="btn btn-primary self-start"
          type="submit"
          disabled={!file || upload.isPending}
        >
          {upload.isPending ? "Uploading…" : "Upload activity"}
        </button>
        {upload.isSuccess && (
          <p role="status">Activity uploaded. Processing may take a moment.</p>
        )}
      </div>
    </form>
  );
}
