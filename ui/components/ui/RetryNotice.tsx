import type { ReactNode } from "react";

type Props = {
  children: ReactNode;
  onRetry: () => void;
  label?: string;
  disabled?: boolean;
};

export default function RetryNotice({
  children,
  onRetry,
  label = "Retry",
  disabled,
}: Props) {
  return (
    <div role="alert">
      {children}{" "}
      <button className="btn btn-sm" onClick={onRetry} disabled={disabled}>
        {label}
      </button>
    </div>
  );
}
