"use client";
import AppCard from "../ui/AppCard";
import ComparisonHeader from "./ComparisonHeader";
import { useSegmentComparison } from "@/lib/useSegmentComparison";
import SegmentComparisonWorkspace from "./SegmentComparisonWorkspace";
export default function SegmentDetailComparisonSection({ id }: { id: string }) {
  const workspace = useSegmentComparison(id);
  return (
    <AppCard
      as="section"
      aria-label="Comparison workspace"
      bodyClassName="gap-3"
    >
      <ComparisonHeader id={id} selected={workspace.selection.selected} />
      {workspace.loading && (
        <p role="status" className="grid min-h-96 place-items-center">
          Loading segment comparison…
        </p>
      )}
      {workspace.error && (
        <p role="alert">
          Comparison could not be loaded. Try again or rebuild activity
          analysis.
        </p>
      )}
      {!workspace.loading && !workspace.error && (
        <SegmentComparisonWorkspace
          points={workspace.points}
          efforts={workspace.efforts}
          remove={workspace.selection.toggle}
        />
      )}
    </AppCard>
  );
}
