"use client";
import Image from "next/image";
import { useState } from "react";
import { useTheme } from "next-themes";
export default function ActivityMapRendererImage({
  id,
  title,
  eager = false,
}: {
  id: string;
  title: string;
  eager?: boolean;
}) {
  const { resolvedTheme = "light" } = useTheme();
  const [failed, setFailed] = useState(false);
  if (failed) return <p role="status">Saved map preview unavailable.</p>;
  return (
    <div className="relative h-[300px] w-full overflow-hidden rounded-box bg-base-200">
      <Image
        unoptimized
        fill
        className="object-contain"
        sizes="(max-width: 72rem) 100vw, 72rem"
        src={`/api/activities/${id}/map.png?theme=${resolvedTheme}`}
        alt={`${title} route`}
        loading={eager ? "eager" : "lazy"}
        onError={() => setFailed(true)}
      />
    </div>
  );
}
