export default function ArchiveRefreshButton({
  loading,
  onRefresh,
}: {
  loading: boolean;
  onRefresh: () => void;
}) {
  return (
    <button
      type="button"
      className="btn btn-sm btn-ghost self-start"
      disabled={loading}
      onClick={onRefresh}
    >
      {loading ? "Refreshing…" : "Refresh status"}
    </button>
  );
}
