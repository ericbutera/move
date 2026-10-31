import type { useActivityUpload } from "@/lib/uploads/useActivityUpload";
import { formatBytes } from "@/lib/uploads/fileFormatting";
import Progress from "./Progress";

type Props = {
  file: File | null;
  onFile: (file: File | null) => void;
  upload: ReturnType<typeof useActivityUpload>;
};

export default function Controls({ file, onFile, upload }: Props) {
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
      {file && (
        <p>
          {file.name} · {formatBytes(file.size)}
        </p>
      )}
      <button
        type="button"
        className="btn btn-primary mt-4"
        disabled={!file || locked}
        onClick={() => file && upload.mutate(file)}
      >
        {upload.isPending ? "Uploading…" : "Upload activity"}
      </button>
      <Progress upload={upload} />
    </fieldset>
  );
}
