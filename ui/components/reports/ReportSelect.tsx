import type { ComponentProps, ReactNode } from "react";
import ListFilterField from "../ui/ListFilterField";
type Props = ComponentProps<typeof ListFilterField> & { leading?: ReactNode };
export default function ReportSelect({ leading, ...props }: Props) {
  return (
    <label className="fieldset min-w-0 w-full gap-1 py-0">
      <span className="fieldset-legend py-0 text-xs">{props.field.label}</span>
      <div className="flex min-w-0 items-center gap-2">
        {leading}
        <ListFilterField {...props} fullWidth />
      </div>
    </label>
  );
}
