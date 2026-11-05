import { Suspense } from "react";
import HeatmapPanel from "@/components/heatmap/HeatmapPanel";
export default function HeatmapPage() {
  return (
    <main className="h-[calc(100dvh-4rem)] overflow-hidden">
      <Suspense
        fallback={
          <p className="p-4" role="status">
            Loading maps…
          </p>
        }
      >
        <HeatmapPanel />
      </Suspense>
    </main>
  );
}
