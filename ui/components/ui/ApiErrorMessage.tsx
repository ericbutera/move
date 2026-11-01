"use client";

import { handleApiError } from "@/lib/apiErrors";

export default function ApiErrorMessage({ error }: { error: unknown }) {
  const { message, errors } = handleApiError(error);
  return (
    <div>
      <p>{message ?? "Request failed"}</p>
      {errors && (
        <ul className="mt-1 list-disc pl-4">
          {Object.entries(errors).map(([field, messages]) => (
            <li key={field}>
              {field}: {messages.join(" ")}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
