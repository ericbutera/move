import { Suspense } from "react";
import SegmentRaceViewer from "@/components/segment-detail/SegmentRaceViewer";
export default async function RacePage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <main className="h-dvh overflow-hidden">
      <Suspense fallback={<p>Loading race…</p>}>
        <SegmentRaceViewer id={id} />
      </Suspense>
    </main>
  );
}
