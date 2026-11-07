"use client";

import { useAdminConfirmation } from "@/lib/useAdminConfirmation";
import Modal from "../ui/Modal";
import ApiErrorMessage from "../ui/ApiErrorMessage";
import ConfirmFooter from "./ConfirmFooter";

type Props = {
  title: string;
  description: string;
  disabled?: boolean;
  error?: unknown;
  onConfirm: () => Promise<unknown>;
  onClose: () => void;
};

export default function AdminConfirm(props: Props) {
  const confirmation = useAdminConfirmation(props.onConfirm, props.onClose);
  const error = confirmation.error ?? props.error;
  return (
    <Modal
      title={props.title}
      disabled={confirmation.pending}
      onClose={props.onClose}
    >
      <p className="mt-4">{props.description}</p>
      {error ? (
        <div role="alert" className="mt-4 text-error">
          <ApiErrorMessage error={error} />
        </div>
      ) : null}
      <ConfirmFooter
        pending={confirmation.pending}
        label={props.title}
        disabled={props.disabled}
        onConfirm={() => void confirmation.confirm()}
        onClose={props.onClose}
      />
    </Modal>
  );
}
