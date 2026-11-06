import CardHeader from "../ui/CardHeader";

export default function UploadHistoryHeader({
  active,
  loading,
  onRefresh,
}: {
  active: number;
  loading: boolean;
  onRefresh: () => void;
}) {
  return (
    <div className="flex items-center justify-between gap-3">
      <CardHeader title="Upload queue" description="Manual file processing" />
      <div className="flex items-center gap-2">
        <button
          type="button"
          className="btn btn-sm btn-ghost"
          disabled={loading}
          onClick={onRefresh}
        >
          Refresh
        </button>
        {active > 0 && (
          <span className="badge badge-info badge-outline">
            {active} active
          </span>
        )}
        {loading && (
          <span
            className="loading loading-spinner loading-xs"
            aria-label="Refreshing upload history"
          />
        )}
      </div>
    </div>
  );
}
