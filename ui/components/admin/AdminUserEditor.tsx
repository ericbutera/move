"use client";

import type { AdminUser } from "@/lib/adminTypes";
import { useAdminUserEditor } from "@/lib/useAdminUserEditor";
import Modal from "../ui/Modal";
import EditFooter from "../ui/EditFooter";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import AdminUserEditFields from "./AdminUserEditFields";

type Props = { user: AdminUser; onClose: () => void };

export default function AdminUserEditor({ user, onClose }: Props) {
  const editor = useAdminUserEditor(user, onClose);
  return (
    <Modal
      title={`Edit ${user.name}`}
      disabled={editor.pending}
      onClose={onClose}
    >
      <form
        className="mt-4 space-y-4"
        onSubmit={(event) => {
          event.preventDefault();
          void editor.save();
        }}
      >
        <AdminUserEditFields
          name={user.name}
          email={user.email}
          editor={editor}
        />
        {editor.error ? (
          <div role="alert" className="text-error">
            <ApiErrorMessage error={editor.error} />
          </div>
        ) : null}
        <EditFooter
          pending={editor.pending}
          canSave={editor.canSave}
          onClose={onClose}
        />
      </form>
    </Modal>
  );
}
