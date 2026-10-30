import type { useRecordingUpload } from "@/lib/uploads/useRecordingUpload";

type Props = { upload: ReturnType<typeof useRecordingUpload> };

export default function UploadProgress({ upload }: Props) {
  return (
    <div aria-live="polite" className="w-full">
      {upload.isPending && (
        <>
          <progress
            className="progress w-full"
            aria-label="Upload progress"
            max={100}
            value={upload.progress}
          />
          <p role="status">Uploading: {upload.progress}%</p>
          <button className="btn btn-sm" onClick={upload.pause}>
            Pause upload
          </button>
        </>
      )}
      {upload.isError && (
        <p role="alert">
          {upload.error.message} Select the same file and upload again to
          resume.
        </p>
      )}
    </div>
  );
}
