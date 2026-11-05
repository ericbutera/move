"use client";
import Image from "next/image";
import { useState } from "react";
type Props = { id: string; title: string; eager: boolean; theme: string };
export default function SavedActivityMapImage({
  id,
  title,
  eager,
  theme,
}: Props) {
  const [failed, setFailed] = useState(false);
  return (
    <div className="relative grid h-[300px] w-full place-items-center overflow-hidden rounded-box bg-base-200">
      {failed ? (
        <div className="space-y-2 text-center">
          <p role="status">Saved map preview unavailable.</p>
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => setFailed(false)}
          >
            Retry preview
          </button>
        </div>
      ) : (
        <Image
          unoptimized
          fill
          className="object-contain"
          sizes="(max-width: 72rem) 100vw, 72rem"
          src={`/api/activities/${id}/map.png?theme=${theme}`}
          alt={`${title} route`}
          loading={eager ? "eager" : "lazy"}
          onError={() => setFailed(true)}
        />
      )}
    </div>
  );
}
