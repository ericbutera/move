import type { useAdminUserEditor } from "@/lib/useAdminUserEditor";

export default function UserAccessFields({
  editor,
}: {
  editor: ReturnType<typeof useAdminUserEditor>;
}) {
  return (
    <fieldset className="fieldset" disabled={editor.pending}>
      <label className="label cursor-pointer justify-start gap-3">
        <input
          type="checkbox"
          className="checkbox checkbox-sm"
          checked={editor.isAdmin}
          onChange={(event) => editor.setAdmin(event.target.checked)}
        />
        Administrator
      </label>
      <label className="label cursor-pointer justify-start gap-3">
        <input
          type="checkbox"
          className="checkbox checkbox-sm"
          checked={editor.disabled}
          onChange={(event) => editor.setDisabled(event.target.checked)}
        />
        Account disabled
      </label>
    </fieldset>
  );
}
