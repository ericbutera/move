"use client";
type Props = {
  from: string;
  to: string;
  change: (key: string, value: string) => void;
};
export default function DateRangeFields({ from, to, change }: Props) {
  return (
    <>
      <label>
        From (UTC)
        <input
          className="input input-sm block"
          type="date"
          value={from.slice(0, 10)}
          onChange={(e) =>
            change("from", e.target.value ? `${e.target.value}T00:00:00Z` : "")
          }
        />
      </label>
      <label>
        Before (UTC)
        <input
          className="input input-sm block"
          type="date"
          value={to.slice(0, 10)}
          onChange={(e) =>
            change("to", e.target.value ? `${e.target.value}T00:00:00Z` : "")
          }
        />
      </label>
    </>
  );
}
