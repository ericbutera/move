type Props = {
  pending: boolean;
  disabled?: boolean;
  label: string;
  onConfirm: () => void;
  onClose: () => void;
};

export default function ConfirmFooter(props: Props) {
  return (
    <div className="modal-action">
      <button
        type="button"
        className="btn btn-ghost"
        disabled={props.pending}
        onClick={props.onClose}
      >
        Cancel
      </button>
      <button
        type="button"
        className="btn btn-primary"
        disabled={props.pending || props.disabled}
        onClick={props.onConfirm}
      >
        {props.pending ? "Working…" : props.label}
      </button>
    </div>
  );
}
