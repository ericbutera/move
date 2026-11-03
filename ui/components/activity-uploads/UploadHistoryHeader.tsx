import CardHeader from "../ui/CardHeader";

export default function UploadHistoryHeader({
  active,
  loading,
}: {
  active: number;
  loading: boolean;
}) {
  return (
    <div className="flex items-center justify-between gap-3">
      <CardHeader title="Upload queue" description="Manual file processing" />
      <div className="flex items-center gap-2">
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
