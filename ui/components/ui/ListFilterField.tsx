import type { FilterField } from "@/lib/listFilters";
import { classNames } from "@/lib/classNames";
import ActivitySportFilter from "../activities/ActivitySportFilter";

type Props = {
  field: FilterField;
  fullWidth?: boolean;
  value: string;
  onChange: (value: string) => void;
};

function controlProps({ field, value, onChange, fullWidth }: Props) {
  return {
    "aria-label": field.label,
    value,
    disabled: field.disabled,
    className: field.options
      ? classNames("select select-sm w-full", !fullWidth && "sm:w-40")
      : "input input-sm w-full sm:w-56",
    onChange: (
      event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>,
    ) => onChange(event.target.value),
  };
}

export default function ListFilterField(props: Props) {
  const { field } = props;
  const control = controlProps(props);
  if (field.type === "activity-sport")
    return (
      <ActivitySportFilter
        value={props.value}
        onChange={props.onChange}
        disabled={field.disabled}
        className={classNames("w-full", !props.fullWidth && "sm:w-40")}
      />
    );
  if (field.options)
    return (
      <select {...control}>
        {field.options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    );
  return (
    <label className="flex w-full max-w-full flex-col gap-1 text-xs sm:w-auto">
      {field.type === "datetime-local" && (
        <span className="opacity-70">{field.label}</span>
      )}
      <input
        {...control}
        type={field.type ?? "search"}
        placeholder={field.placeholder ?? field.label}
      />
    </label>
  );
}
