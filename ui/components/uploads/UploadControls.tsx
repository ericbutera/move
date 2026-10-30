import type { useRecordingUpload } from "@/lib/uploads/useRecordingUpload";
import UploadProgress from "./UploadProgress";

type Props = {
  file: File | null;
  onFile: (file: File | null) => void;
  upload: ReturnType<typeof useRecordingUpload>;
};

export default function UploadControls({ file, onFile, upload }: Props) {
  const locked = upload.isPending || upload.isSuccess;
  return (
    <div className="flex flex-col items-start gap-3">
      <label>
        Recording file
        <input
          className="file-input file-input-bordered block"
          type="file"
          accept=".fit,.tcx,.gpx"
          disabled={locked}
          onChange={(event) => onFile(event.target.files?.[0] || null)}
        />
      </label>
      <button
        className="btn btn-primary"
        disabled={!file || locked}
        onClick={() => file && upload.mutate(file)}
      >
        Upload recording
      </button>
      <UploadProgress upload={upload} />
    </div>
  );
}
