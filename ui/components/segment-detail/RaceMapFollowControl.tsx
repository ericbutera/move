"use client";
export default function RaceMapFollowControl({
  value,
  change,
}: {
  value: boolean;
  change: (value: boolean) => void;
}) {
  return (
    <label className="absolute left-3 top-3 flex items-center gap-2 rounded-box bg-base-100 p-3 shadow">
      <input
        className="checkbox checkbox-sm"
        type="checkbox"
        checked={value}
        onChange={(e) => change(e.target.checked)}
      />
      Follow leader
    </label>
  );
}
