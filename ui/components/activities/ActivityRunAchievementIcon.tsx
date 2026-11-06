import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import type { IconDefinition } from "@fortawesome/fontawesome-svg-core";
type Props = {
  icon: IconDefinition;
  label: string;
  color: string;
  x: number;
  y: number;
};
export default function ActivityRunAchievementIcon({
  icon,
  label,
  color,
  x,
  y,
}: Props) {
  return (
    <svg
      x={x}
      y={y}
      width={16}
      height={16}
      viewBox="0 0 16 16"
      role="img"
      aria-label={label}
      className={color}
    >
      <title>{label}</title>
      <FontAwesomeIcon
        icon={icon}
        width={16}
        height={16}
        aria-hidden="true"
        style={{ filter: "drop-shadow(0 0 1px var(--color-base-100))" }}
      />
    </svg>
  );
}
