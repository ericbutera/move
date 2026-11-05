import { Suspense } from "react";
import PageContent from "@/components/ui/PageContent";
import SegmentReport from "@/components/segment-reports/SegmentReport";
export default function SegmentReportPage() {
  return (
    <PageContent>
      <Suspense fallback={<p role="status">Loading segments…</p>}>
        <SegmentReport kind="progress" />
      </Suspense>
    </PageContent>
  );
}
