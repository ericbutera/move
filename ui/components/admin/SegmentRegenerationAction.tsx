type Props = {
  count: number;
  disabled: boolean;
  onRegenerate: () => void;
};

export default function SegmentRegenerationAction({
  count,
  disabled,
  onRegenerate,
}: Props) {
  return (
    <button
      type="button"
      className="btn btn-primary btn-sm"
      disabled={disabled || count === 0}
      onClick={onRegenerate}
    >
      Regenerate efforts ({count})
    </button>
  );
}
