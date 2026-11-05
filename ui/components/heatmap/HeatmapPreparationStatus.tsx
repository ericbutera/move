import type { components } from "@/lib/openapi";
export default function HeatmapPreparationStatus({
  metadata,
}: {
  metadata: components["schemas"]["HeatmapMetadata"];
}) {
  return (
    <>
      {metadata.pending > 0 && (
        <p role="status" className="heatmap-message">
          {metadata.pending} preparing
        </p>
      )}
      {metadata.overview_limited && (
        <p role="status" className="heatmap-message">
          Overview is unavailable for this selection. Filter by date or zoom in
          to see your routes.
        </p>
      )}
    </>
  );
}
