export default function UploadHistoryNotice({
  loading,
  error,
  empty,
  onRetry,
}: {
  loading: boolean;
  error: boolean;
  empty: boolean;
  onRetry: () => void;
}) {
  if (loading) return <p role="status">Loading uploaded files…</p>;
  if (error)
    return (
      <p role="alert">
        Upload history could not be loaded.{" "}
        <button className="link" onClick={onRetry}>
          Try again
        </button>
      </p>
    );
  return empty ? (
    <div className="alert mt-4">
      No uploads yet. Upload an original FIT, TCX or GPX recording.
    </div>
  ) : null;
}
