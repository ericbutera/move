import type { ComponentPropsWithoutRef, ReactNode } from "react";
import { classNames } from "@/lib/classNames";

type CardHeaderProps = Omit<ComponentPropsWithoutRef<"div">, "title"> & {
  description?: ReactNode;
  title: ReactNode;
};

export default function CardHeader({
  className,
  description,
  title,
  ...props
}: CardHeaderProps) {
  return (
    <div className={classNames("min-w-0", className)} {...props}>
      <h2 className="text-xs font-medium uppercase tracking-[0.24em] text-base-content/50">
        {title}
      </h2>
      {description ? (
        <p className="mt-1 text-sm text-base-content/70">{description}</p>
      ) : null}
    </div>
  );
}
