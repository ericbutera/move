import type { useHeatmapFilters } from "@/lib/useHeatmapFilters";
import HeatmapReadError from "./HeatmapReadError";
import HeatmapPreparationStatus from "./HeatmapPreparationStatus";
export default function HeatmapStatus({
  state,
}: {
  state: ReturnType<typeof useHeatmapFilters>;
}) {
  const updating = state.query.isPlaceholderData;
  const metadata = updating ? undefined : state.query.data;
  const emptyMessage = emptyHeatmapMessage(metadata?.pending);
  const retry = () => {
    void state.query.refetch();
  };
  return (
    <>
      <div className="pointer-events-none absolute inset-x-4 top-1/2 z-10 -translate-y-1/2 text-center">
        {(state.query.isPending || updating) && (
          <p role="status" className="heatmap-message">
            {updating ? "Updating your routes…" : "Loading your routes…"}
          </p>
        )}
        {metadata?.count === 0 && (
          <p role="status" className="heatmap-message">
            {emptyMessage}
          </p>
        )}
      </div>
      <div className="pointer-events-none absolute bottom-12 left-3 z-10 flex max-w-[calc(100%-5rem)] flex-col gap-2 sm:left-4">
        {metadata && <HeatmapPreparationStatus metadata={metadata} />}
        {state.query.isError && <HeatmapReadError retry={retry} />}
      </div>
    </>
  );
}

function emptyHeatmapMessage(pending?: number) {
  return pending
    ? "Your history is being prepared. Routes will appear as they are ready."
    : "No eligible rides match these filters.";
}
