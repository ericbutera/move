import { useAuth } from "@/lib/auth";
import type { LiveRow } from "@/lib/segmentDetail";
import RaceRiderCard from "./RaceRiderCard";
export default function RaceRiders({
  rows,
  remove,
}: {
  rows: LiveRow[];
  remove: (id: string) => void;
}) {
  const { user } = useAuth();
  return (
    <div className="overflow-x-auto pt-44">
      <ul
        className="flex min-w-max items-end gap-3 pb-1"
        aria-label="Race riders"
      >
        {rows.map((row) => (
          <RaceRiderCard
            key={row.effort.id}
            row={row}
            rider={user?.name || "You"}
            remove={remove}
          />
        ))}
      </ul>
    </div>
  );
}
