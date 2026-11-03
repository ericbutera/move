import type { useSegmentUpload } from "@/lib/useSegmentUpload";
import { SEGMENT_FILE_ACCEPT } from "@/lib/segments";

type Props = { upload: ReturnType<typeof useSegmentUpload> };

export default function SegmentFilePicker({ upload }: Props) {
  return (
    <label className="fieldset">
      <span className="fieldset-legend">Segment route file</span>
      <input
        key={upload.inputKey}
        type="file"
        accept={SEGMENT_FILE_ACCEPT}
        className="file-input w-full"
        disabled={upload.mutation.isPending}
        onChange={(event) => upload.chooseFile(event.target.files?.[0] ?? null)}
      />
    </label>
  );
}
