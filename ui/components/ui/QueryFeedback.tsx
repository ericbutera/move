"use client";
type Query = { isPending: boolean; isError: boolean; refetch: () => unknown };
export default function QueryFeedback({
  query,
  pendingLabel,
  errorLabel,
}: {
  query: Query;
  pendingLabel: string;
  errorLabel: string;
}) {
  if (query.isPending) return <p role="status">{pendingLabel}</p>;
  if (!query.isError) return null;
  return (
    <p role="alert">
      {errorLabel}{" "}
      <button
        className="btn btn-sm"
        type="button"
        onClick={() => void query.refetch()}
      >
        Retry
      </button>
    </p>
  );
}
