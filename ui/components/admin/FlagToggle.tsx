"use client";

import { useApi } from "@/lib/useApi";
import { useInvalidateAdmin } from "@/lib/useInvalidateAdmin";
import type { AdminFlag } from "@/lib/adminTypes";
import ApiErrorMessage from "../ui/ApiErrorMessage";

export default function FlagToggle({ flag }: { flag: AdminFlag }) {
  const api = useApi();
  const invalidate = useInvalidateAdmin();
  const mutation = api.useMutation("patch", "/admin/feature-flags/{key}");
  function toggle() {
    void mutation
      .mutateAsync({
        params: { path: { key: flag.key } },
        body: { enabled: !flag.enabled },
      })
      .then(invalidate)
      .catch(() => undefined);
  }
  return (
    <div>
      <input
        type="checkbox"
        className="toggle toggle-success"
        aria-label={`Toggle ${flag.key}`}
        checked={flag.enabled}
        disabled={mutation.isPending}
        onChange={toggle}
      />
      {mutation.error ? (
        <div role="alert" className="text-error">
          <ApiErrorMessage error={mutation.error} />
        </div>
      ) : null}
    </div>
  );
}
