import type { useSegmentMutations } from "@/lib/useSegmentMutations";

export default function SegmentRebuildAction({
  mutations,
}: {
  mutations: ReturnType<typeof useSegmentMutations>;
}) {
  const rebuilding = mutations.rebuild.isPending;
  return (
    <>
      <li>
        <button
          type="button"
          disabled={rebuilding}
          onClick={() => void mutations.rebuildSegment().catch(() => undefined)}
        >
          {rebuilding ? "Queueing rebuild…" : "Rebuild results"}
        </button>
      </li>
    </>
  );
}
