import type { FilterField } from "@/lib/listFilters";

type Props = {
  field: FilterField;
  value: string;
  onChange: (value: string) => void;
};

export default function ListFilterField({ field, value, onChange }: Props) {
  const control = {
    "aria-label": field.label,
    value,
    onChange: (
      event: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>,
    ) => onChange(event.target.value),
  };
  if (field.options)
    return (
      <select {...control} className="select select-sm w-40">
        {field.options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    );
  return (
    <input
      {...control}
      type="search"
      placeholder={field.placeholder ?? field.label}
      className="input input-sm w-56 max-w-full"
    />
  );
}
