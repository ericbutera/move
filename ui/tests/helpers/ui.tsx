import type { ComponentProps } from "react";

export function TestLink(props: ComponentProps<"a">) {
  return <a {...props} />;
}
