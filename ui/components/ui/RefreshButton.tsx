export default function RefreshButton({
  loading,
  onRefresh,
  label = "Refresh",
}: {
  label?: string;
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
      {loading ? "Refreshing…" : label}
    </button>
  );
}
