"use client";

import {
  useEffect,
  useRef,
  useId,
  type ReactNode,
  type SyntheticEvent,
} from "react";

type Props = {
  title: string;
  disabled: boolean;
  onClose: () => void;
  children: ReactNode;
};

export default function Modal(props: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const title = useId();
  useEffect(() => {
    ref.current?.showModal();
  }, []);
  function cancel(event: SyntheticEvent) {
    if (props.disabled) event.preventDefault();
    else props.onClose();
  }
  return (
    <dialog
      ref={ref}
      className="modal"
      aria-labelledby={title}
      onCancel={cancel}
    >
      <div className="modal-box max-w-lg">
        <h2 id={title} className="text-xl font-semibold text-base-content">
          {props.title}
        </h2>
        {props.children}
      </div>
      <button
        type="button"
        className="modal-backdrop"
        aria-label="Close dialog"
        disabled={props.disabled}
        onClick={props.onClose}
      />
    </dialog>
  );
}
