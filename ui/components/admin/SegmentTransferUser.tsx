"use client";
import type { TransferPanel } from "@/lib/useSegmentTransferPanel";
export default function SegmentTransferUser({
  panel,
}: {
  panel: TransferPanel;
}) {
  return (
    <label className="form-control min-w-56 max-w-full">
      <span className="label-text mb-1">
        {panel.kind === "export" ? "Source user" : "Destination user"}
      </span>
      <select
        className="select select-bordered"
        value={panel.owner}
        onChange={(event) => panel.changeOwner(event.target.value)}
      >
        <option value="">Choose a user</option>
        {panel.users.data?.map((user) => (
          <option key={user.id} value={user.id}>
            {user.label}
          </option>
        ))}
      </select>
      {panel.users.error && (
        <span role="alert" className="text-error">
          Could not load users.
        </span>
      )}
    </label>
  );
}
