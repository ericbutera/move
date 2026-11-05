import { Suspense } from "react";
import SegmentBuilderPage from "@/components/segment-builder/SegmentBuilderPage";
export default function BuilderPage() {
  return (
    <main className="mx-auto w-full max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
      <Suspense fallback={<p>Loading segment builder…</p>}>
        <SegmentBuilderPage />
      </Suspense>
    </main>
  );
}
