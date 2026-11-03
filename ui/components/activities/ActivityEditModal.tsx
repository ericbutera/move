"use client";

import Modal from "../ui/Modal";
import ActivityEditForm from "./ActivityEditForm";
import { useActivityEditor } from "@/lib/useActivityEditor";
import type { ActivityDetails } from "@/lib/activityEdit";

type Props = { activity: ActivityDetails; onClose: () => void };

export default function ActivityEditModal(props: Props) {
  const editor = useActivityEditor(props.activity, props.onClose);
  return (
    <Modal
      title="Edit activity"
      disabled={editor.pending}
      onClose={props.onClose}
    >
      <ActivityEditForm editor={editor} onClose={props.onClose} />
    </Modal>
  );
}
