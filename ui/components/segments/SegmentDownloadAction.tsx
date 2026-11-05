"use client";
import { useSegmentDownload } from "@/lib/useSegmentDownload";
import type { Segment } from "@/lib/segments";
export default function SegmentDownloadAction({
  segment,
}: {
  segment: Segment;
}) {
  const { pending, failed, download } = useSegmentDownload(segment);
  return (
    <>
      <li>
        <button
          type="button"
          disabled={pending}
          onClick={() => void download()}
        >
          {pending ? "Preparing download…" : "Download segment"}
        </button>
      </li>
      {failed && (
        <li>
          <p role="alert" className="text-error">
            Could not download this segment. Try again.
          </p>
        </li>
      )}
    </>
  );
}
