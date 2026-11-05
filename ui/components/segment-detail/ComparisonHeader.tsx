import Link from "next/link";
import CardHeader from "../ui/CardHeader";
import InfoTooltip from "../ui/InfoTooltip";
export default function ComparisonHeader({
  id,
  selected,
}: {
  id: string;
  selected: string[];
}) {
  const href = "/segments/" + id + "/race?efforts=" + selected.join(",");
  const action = selected.length > 0 && (
    <Link
      className="btn btn-sm btn-outline normal-case tracking-normal"
      href={href}
    >
      Open race viewer
    </Link>
  );
  const help = (
    <InfoTooltip
      label="Comparison workspace details"
      tip="Playback follows elapsed time so positions, leader gaps, speed, and heart rate update on every frame."
    />
  );
  return (
    <CardHeader
      className="flex-wrap"
      title="Comparison workspace"
      titleExtras={help}
      actions={action}
    />
  );
}
