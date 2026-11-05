export default function InfoTooltip({
  label,
  tip,
}: {
  label: string;
  tip: string;
}) {
  return (
    <span
      className="tooltip tooltip-bottom tooltip-end normal-case tracking-normal before:max-w-56"
      data-tip={tip}
    >
      <button
        type="button"
        className="btn btn-ghost btn-xs btn-circle"
        aria-label={label}
      >
        ⓘ
      </button>
    </span>
  );
}
