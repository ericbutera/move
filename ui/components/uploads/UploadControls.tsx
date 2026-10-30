import type { useRecordingUpload } from "@/lib/uploads/useRecordingUpload";
import SelectedRecording from "./SelectedRecording";
import UploadProgress from "./UploadProgress";

type Props = {
  file: File | null;
  onFile: (file: File | null) => void;
  upload: ReturnType<typeof useRecordingUpload>;
};

export default function UploadControls({ file, onFile, upload }: Props) {
  const locked = upload.isPending || upload.isSuccess;
  return (
    <fieldset className="fieldset rounded-box border border-base-300 bg-base-200 p-4">
      <legend className="fieldset-legend">Activity file</legend>
      <input
        className="file-input file-input-bordered w-full"
        aria-label="Activity file"
        type="file"
        accept=".fit,.tcx,.gpx"
        disabled={locked}
        onChange={(event) => onFile(event.target.files?.[0] || null)}
      />
      <SelectedRecording file={file} />
      <div className="mt-4 flex flex-wrap items-center gap-3">
        <button
          type="button"
          className="btn btn-primary"
          disabled={!file || locked}
          onClick={() => file && upload.mutate(file)}
        >
          {upload.isPending ? "Uploading activity..." : "Upload activity"}
        </button>
        <div className="badge badge-ghost">Maximum file size: 128 MiB.</div>
      </div>
      <UploadProgress upload={upload} />
    </fieldset>
  );
}
