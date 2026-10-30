import type { ImportResult } from "@/lib/activities/types";

const presentation: Record<string, [string, string]> = {
  processing: ["processing", "badge-info"],
  imported: ["processed", "badge-success"],
  rejected_duplicate: ["duplicate", "badge-neutral"],
  failed: ["failed", "badge-error"],
  cancelled: ["cancelled", "badge-warning"],
  not_submitted: ["queued", "badge-warning"],
  unavailable: ["unavailable", "badge-ghost"],
};

export default function ImportStatusBadge({
  status,
}: {
  status?: ImportResult["status"];
}) {
  const [label, color] =
    presentation[status || "not_submitted"] ?? presentation.unavailable;
  return (
    <span className={`badge ${color} badge-outline uppercase`}>{label}</span>
  );
}
