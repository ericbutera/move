import type { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import SelectedActivity from "./SelectedActivity";
import UploadProgress from "./UploadProgress";

type Props = {
  file: File | null;
  onFile: (file: File | null) => void;
  upload: ReturnType<typeof useActivityUpload>;
};

export default function UploadControls({ file, onFile, upload }: Props) {
  const label = "Activity file";
  const action = "Upload activity";
  const locked = upload.isPending || upload.isSuccess;
  return (
    <fieldset className="fieldset rounded-box border border-base-300 bg-base-200 p-4">
      <legend className="fieldset-legend">{label}</legend>
      <input
        className="file-input file-input-bordered w-full"
        aria-label={label}
        type="file"
        accept=".fit,.tcx,.gpx"
        disabled={locked}
        onChange={(event) => onFile(event.target.files?.[0] || null)}
      />
      <SelectedActivity file={file} />
      <div className="mt-4 flex flex-wrap items-center gap-3">
        <button
          type="button"
          className="btn btn-primary"
          disabled={!file || locked}
          onClick={() => file && upload.mutate(file)}
        >
          {upload.isPending ? "Uploading..." : action}
        </button>
        <div className="badge badge-ghost">
          Single activity: under 50 MB. No transfer resume.
        </div>
      </div>
      <UploadProgress upload={upload} />
    </fieldset>
  );
}
