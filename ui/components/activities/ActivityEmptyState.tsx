import type { ReactNode } from "react";

export default function ActivityEmptyState({
  children,
}: {
  children: ReactNode;
}) {
  return (
    <div className="alert mt-5">
      <span>{children}</span>
    </div>
  );
}
