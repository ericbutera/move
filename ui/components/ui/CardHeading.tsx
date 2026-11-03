import type { ReactNode } from "react";

type Props = { title?: ReactNode; extras?: ReactNode; description?: ReactNode };

export default function CardHeading(props: Props) {
  return (
    <>
      <div className="flex items-center gap-2 text-xs font-medium uppercase tracking-[0.24em] text-base-content/50">
        <h2>{props.title}</h2>
        {props.extras}
      </div>
      {props.description && (
        <p className="mt-1 text-sm text-base-content/70">{props.description}</p>
      )}
    </>
  );
}
