type Props = { percentage: number; pause: () => void };
export default function TransferProgress({ percentage, pause }: Props) {
  return (
    <div className="space-y-2">
      <progress
        className="progress"
        value={percentage}
        max={100}
        aria-label="Archive transfer"
      />
      <button className="btn" type="button" onClick={pause}>
        Pause transfer
      </button>
    </div>
  );
}
