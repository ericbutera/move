"use client";

import { useAdminConfirmation } from "@/lib/useAdminConfirmation";
import Modal from "../ui/Modal";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import ConfirmFooter from "./ConfirmFooter";

type Props = {
  title: string;
  description: string;
  onConfirm: () => Promise<unknown>;
  onClose: () => void;
};

export default function AdminConfirm(props: Props) {
  const confirmation = useAdminConfirmation(props.onConfirm, props.onClose);
  return (
    <Modal
      title={props.title}
      disabled={confirmation.pending}
      onClose={props.onClose}
    >
      <p className="mt-4">{props.description}</p>
      {confirmation.error ? (
        <div role="alert" className="mt-4 text-error">
          <ApiErrorMessage error={confirmation.error} />
        </div>
      ) : null}
      <ConfirmFooter
        pending={confirmation.pending}
        label={props.title}
        onConfirm={() => void confirmation.confirm()}
        onClose={props.onClose}
      />
    </Modal>
  );
}
