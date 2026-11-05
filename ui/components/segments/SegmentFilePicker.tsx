import type { useSegmentUpload } from "@/lib/useSegmentUpload";
import { SEGMENT_FILE_ACCEPT } from "@/lib/segments";

export default function SegmentFilePicker({
  upload,
}: {
  upload: ReturnType<typeof useSegmentUpload>;
}) {
  return (
    <>
      <input
        key={upload.inputKey}
        type="file"
        aria-label="Segment route file"
        accept={SEGMENT_FILE_ACCEPT}
        className="file-input file-input-bordered w-full"
        disabled={upload.mutation.isPending}
        onChange={(event) => upload.chooseFile(event.target.files?.[0] ?? null)}
      />
      {upload.file && (
        <div className="card bg-base-100 shadow-sm">
          <div className="card-body p-4 text-sm">
            <span className="font-medium">{upload.file.name}</span>
          </div>
        </div>
      )}
    </>
  );
}
