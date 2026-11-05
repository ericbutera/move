"use client";
import { useTheme } from "next-themes";
import SavedActivityMapImage from "./SavedActivityMapImage";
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
  return (
    <SavedActivityMapImage
      key={id + ":" + resolvedTheme}
      id={id}
      title={title}
      eager={eager}
      theme={resolvedTheme}
    />
  );
}
