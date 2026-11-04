import { Suspense } from "react";
import SegmentDetailPanel from "@/components/segment-detail/SegmentDetailPanel";
export default async function SegmentPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <main className="mx-auto w-full max-w-6xl px-4 py-8">
      <Suspense fallback={<p>Loading segment…</p>}>
        <SegmentDetailPanel id={id} />
      </Suspense>
    </main>
  );
}
