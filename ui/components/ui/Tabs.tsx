import { navigateTabs } from "@/lib/tabNavigation";

type Props = {
  id: string;
  label: string;
  selected: string;
  onChange: (key: string) => void;
  choices: Array<{ key: string; label: string; count?: number }>;
};

export default function Tabs(props: Props) {
  return (
    <div role="tablist" aria-label={props.label} className="tabs tabs-border">
      {props.choices.map((tab) => (
        <button
          key={tab.key}
          id={`${props.id}-${tab.key}-tab`}
          type="button"
          role="tab"
          className={`tab gap-2 ${props.selected === tab.key ? "tab-active" : ""}`}
          aria-label={
            tab.count === undefined ? tab.label : `${tab.label} (${tab.count})`
          }
          aria-selected={props.selected === tab.key}
          aria-controls={`${props.id}-${tab.key}-panel`}
          tabIndex={props.selected === tab.key ? 0 : -1}
          onClick={() => props.onChange(tab.key)}
          onKeyDown={navigateTabs}
        >
          {tab.label}
          {tab.count !== undefined && (
            <span className="text-xs tabular-nums opacity-60">{tab.count}</span>
          )}
        </button>
      ))}
    </div>
  );
}
