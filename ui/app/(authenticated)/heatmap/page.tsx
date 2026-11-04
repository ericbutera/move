import { Suspense } from "react";
import HeatmapPanel from "@/components/heatmap/HeatmapPanel";
export default function HeatmapPage() {
  return (
    <main className="mx-auto w-full max-w-7xl px-4 py-8">
      <Suspense fallback={<p>Loading heatmap…</p>}>
        <HeatmapPanel />
      </Suspense>
    </main>
  );
}
