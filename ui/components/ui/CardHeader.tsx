import type { ComponentPropsWithoutRef, ReactNode } from "react";
import { classNames } from "@/lib/classNames";
import CardHeading from "./CardHeading";

type Props = Omit<ComponentPropsWithoutRef<"div">, "title"> & {
  actions?: ReactNode;
  description?: ReactNode;
  title?: ReactNode;
  titleExtras?: ReactNode;
};

export default function CardHeader({
  actions,
  children,
  className,
  description,
  title,
  titleExtras,
  ...props
}: Props) {
  return (
    <div
      className={classNames(
        "flex items-start justify-between gap-3",
        className,
      )}
      {...props}
    >
      <div className="min-w-0">
        {children ?? (
          <CardHeading
            title={title}
            extras={titleExtras}
            description={description}
          />
        )}
      </div>
      {actions && (
        <div className="flex flex-wrap items-center justify-end gap-2">
          {actions}
        </div>
      )}
    </div>
  );
}
