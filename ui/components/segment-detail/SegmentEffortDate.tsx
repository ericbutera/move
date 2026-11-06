import { formatDateTime } from "@/lib/dateFormatting";

export default function SegmentEffortDate({
  startedAt,
}: {
  startedAt: string | null;
}) {
  return (
    <td className="whitespace-nowrap text-sm text-base-content/70">
      {startedAt ? (
        <time dateTime={startedAt}>{formatDateTime(startedAt)}</time>
      ) : (
        "Untimed"
      )}
    </td>
  );
}
