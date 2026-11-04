"use client";
import Image from "next/image";
import { useState } from "react";
import { useTheme } from "next-themes";
export default function ActivityMapRendererImage({
  id,
  title,
}: {
  id: string;
  title: string;
}) {
  const { resolvedTheme = "light" } = useTheme();
  const [failed, setFailed] = useState(false);
  if (failed) return <p role="status">Saved map preview unavailable.</p>;
  return (
    <Image
      unoptimized
      className="h-[300px] w-full rounded-box object-contain bg-base-200"
      src={`/api/activities/${id}/map.png?theme=${resolvedTheme}`}
      alt={`${title} route`}
      width={1000}
      height={300}
      loading="lazy"
      onError={() => setFailed(true)}
    />
  );
}
