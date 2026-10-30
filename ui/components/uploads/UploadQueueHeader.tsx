export default function UploadQueueHeader({ fetching }: { fetching: boolean }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <div>
        <p className="text-sm text-base-content/60">Upload queue</p>
        <h3 className="text-lg font-semibold">Manual file processing</h3>
      </div>
      {fetching && (
        <span
          className="loading loading-spinner loading-xs"
          aria-label="Checking processing status"
          role="status"
        />
      )}
    </div>
  );
}
