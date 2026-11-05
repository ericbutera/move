const ACTIVE = "badge-outline border-current bg-base-100 text-base-content";
const INACTIVE =
  "border-transparent bg-base-300/80 text-base-content/55 opacity-70";
type Props = {
  label: string;
  color: string;
  active?: boolean;
  onClick?: () => void;
};
export default function FitnessSeriesControl({
  label,
  color,
  active,
  onClick,
}: Props) {
  const contents = (
    <>
      <span
        className="inline-block size-2.5 rounded-full"
        style={{ backgroundColor: color }}
      />
      {label}
    </>
  );
  if (!onClick)
    return (
      <span className="badge badge-outline gap-2 px-3 py-3">{contents}</span>
    );
  return (
    <button
      type="button"
      className={
        "badge gap-2 px-3 py-3 transition " + (active ? ACTIVE : INACTIVE)
      }
      aria-pressed={active}
      onClick={onClick}
    >
      {contents}
    </button>
  );
}
