import ApiErrorMessage from "../ui/ApiErrorMessage";
import type { useSegmentUpload } from "@/lib/useSegmentUpload";

type Props = { upload: ReturnType<typeof useSegmentUpload> };

export default function SegmentUploadFeedback({ upload }: Props) {
  return (
    <>
      {upload.error && (
        <p role="alert" className="text-error">
          {upload.error}
        </p>
      )}
      {upload.mutation.isError && (
        <div role="alert" className="text-error">
          <ApiErrorMessage error={upload.mutation.error} />
        </div>
      )}
      {upload.message && (
        <p role="status" className="text-success">
          {upload.message}
        </p>
      )}
    </>
  );
}
