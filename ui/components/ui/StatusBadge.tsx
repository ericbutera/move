type Props = { active: boolean; yes: string; no: string };

export default function StatusBadge(props: Props) {
  return (
    <span
      className={`badge badge-sm ${props.active ? "badge-success" : "badge-neutral"}`}
    >
      {props.active ? props.yes : props.no}
    </span>
  );
}
