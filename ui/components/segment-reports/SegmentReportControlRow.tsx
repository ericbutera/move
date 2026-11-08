import type { ReactNode } from "react";
export default function SegmentReportControlRow({
  children,
}: {
  children: ReactNode;
}) {
  return (
    <div className="grid grid-cols-[minmax(0,1fr)_2.5rem_2.5rem] items-end gap-2">
      {children}
    </div>
  );
}
