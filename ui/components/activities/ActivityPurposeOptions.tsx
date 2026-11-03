import type { ActivityPurposeProps } from "./ActivityPurposeSelect";

export default function ActivityPurposeOptions(props: ActivityPurposeProps) {
  return (
    <ul
      role="menu"
      tabIndex={0}
      className="dropdown-content menu z-20 mt-2 w-40 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg"
    >
      {(["training", "race"] as const).map((value) => (
        <li key={value}>
          <button
            type="button"
            role="menuitemradio"
            disabled={props.disabled}
            aria-checked={props.value === value}
            onClick={() => props.onChange(value)}
          >
            {value === "race" ? "Race" : "Training"}
          </button>
        </li>
      ))}
    </ul>
  );
}
