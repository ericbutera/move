import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faArrowsRotate } from "@fortawesome/free-solid-svg-icons";

export default function RefreshButton({
  loading,
  onRefresh,
  label = "Refresh",
  iconOnly = false,
}: {
  label?: string;
  loading: boolean;
  onRefresh: () => void;
  iconOnly?: boolean;
}) {
  const text = loading ? "Refreshing…" : label;
  return (
    <button
      type="button"
      className={`btn btn-sm btn-ghost self-start${iconOnly ? " btn-square" : ""}`}
      aria-label={text}
      aria-busy={loading}
      title={text}
      disabled={loading}
      onClick={onRefresh}
    >
      {iconOnly ? (
        <FontAwesomeIcon
          icon={faArrowsRotate}
          className={
            loading
              ? "size-4 animate-spin motion-reduce:animate-none"
              : "size-4"
          }
          aria-hidden="true"
        />
      ) : (
        text
      )}
    </button>
  );
}
