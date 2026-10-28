import type { ComponentPropsWithoutRef } from "react";
import { classNames } from "@/lib/classNames";

type AppCardProps = ComponentPropsWithoutRef<"div"> & {
  as?: "article" | "div" | "section";
  bodyClassName?: string;
};

export default function AppCard({
  as: Component = "div",
  bodyClassName,
  children,
  className,
  ...props
}: AppCardProps) {
  return (
    <Component
      className={classNames("card bg-base-100 shadow-xl", className)}
      {...props}
    >
      <div className={classNames("card-body", bodyClassName)}>{children}</div>
    </Component>
  );
}
