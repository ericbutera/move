import type { useSegmentUpload } from "@/lib/useSegmentUpload";
type Props = { upload: ReturnType<typeof useSegmentUpload> };
export default function SegmentUploadFeedback({ upload }: Props) {
  return upload.error ? (
    <p role="alert" className="text-error">
      {upload.error}
    </p>
  ) : null;
}
