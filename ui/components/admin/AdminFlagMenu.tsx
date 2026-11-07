import type { AdminFlag } from "@/lib/adminTypes";
import ActionMenu from "../ui/ActionMenu";

type Props = { flag: AdminFlag; pending: boolean; onToggle: () => void };

export default function AdminFlagMenu({ flag, pending, onToggle }: Props) {
  return (
    <ActionMenu label={`Open actions for ${flag.key}`}>
      <li>
        <button type="button" disabled={pending} onClick={onToggle}>
          {flag.enabled ? "Disable feature flag" : "Enable feature flag"}
        </button>
      </li>
    </ActionMenu>
  );
}
