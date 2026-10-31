import type { useActivityUpload } from "@/lib/uploads/useActivityUpload";

type Props = { upload: ReturnType<typeof useActivityUpload> };

export default function Progress({ upload }: Props) {
  return (
    <div aria-live="polite" className="w-full">
      {upload.isPending && (
        <>
          <progress
            className="progress w-full"
            aria-label="Upload progress"
            max={100}
          />
          <p role="status">Uploading activity…</p>
          <button type="button" className="btn btn-sm" onClick={upload.cancel}>
            Cancel upload
          </button>
        </>
      )}
      {upload.isError && (
        <p role="alert">{upload.error.message} Upload the file again.</p>
      )}
    </div>
  );
}
