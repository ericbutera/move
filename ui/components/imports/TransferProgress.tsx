"use client";

type Props = {
  progress: number;
  sending: boolean;
  error: string;
  pause: () => void;
};

export default function TransferProgress({
  progress,
  sending,
  error,
  pause,
}: Props) {
  return (
    <div className="flex flex-col gap-2">
      {sending && (
        <>
          <progress
            className="progress progress-primary w-full"
            max={100}
            value={progress}
            aria-label="History upload"
          />
          <p role="status">{progress}% uploaded</p>
          <button className="btn self-start" type="button" onClick={pause}>
            Pause upload
          </button>
        </>
      )}
      {error && (
        <p role="alert">
          Upload stopped. Select the same file and resume. {error}
        </p>
      )}
      <p className="text-sm">
        To resume after a connection failure or page reload, select the same ZIP
        and provider again.
      </p>
    </div>
  );
}
