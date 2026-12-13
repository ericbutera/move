import type { ReactNode } from "react";

export default function ActivityPreviewFrame({
  children,
  className = "",
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <div
      className={
        "relative grid aspect-[10/3] w-full place-items-center overflow-hidden rounded-box bg-base-200 " +
        className
      }
    >
      {children}
    </div>
  );
}
