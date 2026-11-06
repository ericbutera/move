import type { components } from "@/lib/openapi";

type Summary = components["schemas"]["ArchiveSummary"];

export default function ArchiveSummary({
  summary,
  running = false,
}: {
  summary?: Summary;
  running?: boolean;
}) {
  if (!summary) return null;
  return (
    <div className="flex flex-col gap-3">
      <p>
        {summary.processed} activities saved or already present;{" "}
        {summary.failed} failed. {summary.skipped} non-activity files skipped.
      </p>
      {running && (
        <p>
          {summary.total} activity files found so far. More may be found as the
          archive is read.
        </p>
      )}
      {summary.errors.length > 0 && (
        <ul className="list-disc pl-5">
          {summary.errors.map((error, index) => (
            <li key={`${index}-${error.filename}`}>
              {error.filename}: {error.message}
            </li>
          ))}
        </ul>
      )}
      {summary.failed > summary.errors.length && (
        <p>Showing the first {summary.errors.length} failures.</p>
      )}
    </div>
  );
}
