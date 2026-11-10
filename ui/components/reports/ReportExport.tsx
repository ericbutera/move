import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faDownload } from "@fortawesome/free-solid-svg-icons";
import { useReportExport } from "@/lib/useReportExport";
import type { ReportQuery } from "@/lib/reports";
export default function ReportExport({
  filters,
  disabled,
}: {
  filters: ReportQuery;
  disabled: boolean;
}) {
  const { pending, error, download } = useReportExport(filters);
  const label = pending ? "Exporting CSV…" : "Export CSV";
  return (
    <div className="text-right">
      <button
        type="button"
        className="btn btn-ghost btn-sm btn-square"
        aria-label={label}
        title={label}
        aria-busy={pending}
        disabled={disabled || pending}
        onClick={() => void download()}
      >
        {pending ? (
          <span
            className="loading loading-spinner loading-xs"
            aria-hidden="true"
          />
        ) : (
          <FontAwesomeIcon
            icon={faDownload}
            className="size-4"
            aria-hidden="true"
          />
        )}
      </button>
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
