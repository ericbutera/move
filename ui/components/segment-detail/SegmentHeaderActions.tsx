"use client";
import { useRouter } from "next/navigation";
import { useSegmentMutations } from "@/lib/useSegmentMutations";
import type { Segment } from "@/lib/segments";
import SegmentManagementCell from "../segments/SegmentManagementCell";

export default function SegmentHeaderActions({
  segment,
}: {
  segment: Segment;
}) {
  const mutations = useSegmentMutations(segment.id);
  const router = useRouter();
  return (
    <div>
      <div className="join self-start sm:self-end">
        <select
          aria-label="Segment mode"
          className="select select-bordered select-sm join-item min-w-[6rem] bg-base-100"
          value={segment.mode}
          disabled={mutations.update.isPending}
          onChange={(event) => {
            void mutations
              .save({ mode: event.target.value as Segment["mode"] })
              .catch(() => undefined);
          }}
        >
          <option value="xc">XC</option>
          <option value="dh">DH</option>
        </select>
        <SegmentManagementCell
          segment={segment}
          onDeleted={() => router.push("/segments")}
        />
      </div>
      {mutations.update.isError && (
        <p role="alert" className="text-sm text-error">
          Could not change segment mode.
        </p>
      )}
    </div>
  );
}
