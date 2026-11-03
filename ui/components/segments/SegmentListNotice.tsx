type Props = {
  pending: boolean;
  error: boolean;
  empty: boolean;
  filtered: boolean;
  onRetry: () => void;
};

export default function SegmentListNotice(props: Props) {
  if (props.pending) return <p role="status">Loading segments…</p>;
  if (props.error)
    return (
      <div role="alert" className="alert alert-error">
        <span>Segments could not be loaded.</span>
        <button className="btn btn-sm" onClick={props.onRetry}>
          Try again
        </button>
      </div>
    );
  if (!props.empty) return null;
  return (
    <p className="py-6 text-base-content/70">
      {props.filtered
        ? "No segments match these filters."
        : "No segments yet. Import a route file to get started."}
    </p>
  );
}
