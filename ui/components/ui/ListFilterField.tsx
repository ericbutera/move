import type { FilterField } from "@/lib/listFilters";
import { classNames } from "@/lib/classNames";

type Props = {
  field: FilterField;
  fullWidth?: boolean;
  value: string;
  onChange: (value: string) => void;
};

function controlProps({ field, value, onChange }: Props) {
  return {
    "aria-label": field.label,
    value,
    disabled: field.disabled,
    onChange: (
      event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>,
    ) => onChange(event.target.value),
  };
}

export default function ListFilterField(props: Props) {
  const { field } = props;
  const control = controlProps(props);
  if (field.options)
    return (
      <select
        {...control}
        className={classNames(
          "select select-sm w-full",
          !props.fullWidth && "sm:w-40",
        )}
      >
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
        className="input input-sm w-full sm:w-56"
      />
    </label>
  );
}
