"use client";

import Modal from "../ui/Modal";
import SegmentEditFields from "./SegmentEditFields";
import EditFooter from "../ui/EditFooter";
import { useSegmentEditor } from "@/lib/useSegmentEditor";
import type { Segment } from "@/lib/segments";

type Props = { segment: Segment; onClose: () => void };

export default function SegmentEditModal({ segment, onClose }: Props) {
  const editor = useSegmentEditor(segment, onClose);
  function submit(event: React.SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    editor.save();
  }
  return (
    <Modal title="Edit segment" disabled={editor.pending} onClose={onClose}>
      <form className="mt-4 grid gap-4" onSubmit={submit}>
        <SegmentEditFields editor={editor} />
        {editor.error && (
          <p role="alert" className="text-error">
            Could not save this segment. Try again.
          </p>
        )}
        <EditFooter
          pending={editor.pending}
          canSave={editor.canSave}
          onClose={onClose}
        />
      </form>
    </Modal>
  );
}
