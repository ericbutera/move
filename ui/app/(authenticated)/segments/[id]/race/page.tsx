import { Suspense } from "react";
import SegmentRaceViewer from "@/components/segment-detail/SegmentRaceViewer";
export default async function RacePage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <main className="mx-auto w-full max-w-7xl px-4 py-8">
      <Suspense fallback={<p>Loading race…</p>}>
        <SegmentRaceViewer id={id} />
      </Suspense>
    </main>
  );
}
