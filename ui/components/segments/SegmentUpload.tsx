"use client";

import AppCard from "../ui/AppCard";
import { useSegmentUpload } from "@/lib/useSegmentUpload";
import SegmentFilePicker from "./SegmentFilePicker";
import SegmentUploadFeedback from "./SegmentUploadFeedback";

type Props = { onUploaded: () => void };

export default function SegmentUpload({ onUploaded }: Props) {
  const upload = useSegmentUpload(onUploaded);
  function submit(event: React.SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    void upload.upload();
  }
  return (
    <AppCard as="section" aria-label="Import segment">
      <h2 className="text-xl font-semibold">Import segment</h2>
      <p className="text-sm text-base-content/70">
        Upload one continuous GPX or TCX route, up to 5 MiB.
      </p>
      <form className="mt-4 flex flex-col gap-3" onSubmit={submit}>
        <SegmentFilePicker upload={upload} />
        <SegmentUploadFeedback upload={upload} />
        <button
          className="btn btn-primary self-start"
          type="submit"
          disabled={!upload.file || !!upload.error || upload.mutation.isPending}
        >
          {upload.mutation.isPending ? "Importing…" : "Import segment"}
        </button>
      </form>
    </AppCard>
  );
}
