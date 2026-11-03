import type { UploadMessage } from "@/lib/uploadPresentation";

export default function UploadFeedback({
  messages,
}: {
  messages: UploadMessage[];
}) {
  return (
    <div aria-live="polite" className="space-y-2">
      {messages.map((message, index) => (
        <p
          key={`${message.file}-${index}`}
          role={message.error ? "alert" : "status"}
          className={message.error ? "text-error" : "text-success"}
        >
          {message.file}: {message.text}
        </p>
      ))}
    </div>
  );
}
