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
          {rebuilding ? "Matching history…" : "Rebuild results"}
        </button>
      </li>
      {mutations.rebuild.isError && (
        <li>
          <p role="alert" className="text-error">
            Could not request a rebuild. Try again.
          </p>
        </li>
      )}
      {mutations.rebuild.isSuccess && (
        <li>
          <p role="status">Rebuild requested.</p>
        </li>
      )}
    </>
  );
}
