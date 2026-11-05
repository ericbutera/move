import { useSegmentUpload } from "@/lib/useSegmentUpload";
import SegmentFilePicker from "./SegmentFilePicker";
import SegmentUploadFeedback from "./SegmentUploadFeedback";

export default function SegmentUploadForm({
  upload,
}: {
  upload: ReturnType<typeof useSegmentUpload>;
}) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        void upload.upload();
      }}
    >
      <fieldset className="fieldset rounded-box border border-base-300 bg-base-200 p-4">
        <legend className="fieldset-legend">Segment route file</legend>
        <SegmentFilePicker upload={upload} />
        <SegmentUploadFeedback upload={upload} />
        <div className="mt-4 flex flex-wrap items-center gap-3">
          <button
            className="btn btn-primary"
            type="submit"
            disabled={
              !upload.file || !!upload.error || upload.mutation.isPending
            }
          >
            {upload.mutation.isPending ? "Importing…" : "Import segment"}
          </button>
          <span className="text-xs text-base-content/60">
            GPX or TCX, up to 5 MiB
          </span>
        </div>
      </fieldset>
    </form>
  );
}
