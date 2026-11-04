export default function HeartRateCeilingFields({
  ceilings,
}: {
  ceilings: number[];
}) {
  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
      {[1, 2, 3, 4].map((zone) => (
        <label key={zone} className="flex flex-col gap-1">
          Z{zone} ceiling (bpm)
          <input
            type="number"
            className="input w-full"
            name={`ceiling_${zone}`}
            min={40}
            max={240}
            step={1}
            required
            defaultValue={ceilings[zone - 1] ?? ""}
          />
        </label>
      ))}
    </div>
  );
}
