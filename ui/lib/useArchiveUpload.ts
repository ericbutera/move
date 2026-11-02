"use client";

import { useRouter } from "next/navigation";
import { useArchiveTransfer } from "./useArchiveTransfer";
import { useApi } from "./useApi";
import { useAuth } from "./auth";
import { useConfig } from "./config-context";
import type { ArchiveTransfer, TransferOptions } from "./archiveTransfer";

type Provider = TransferOptions["provider"];

function useCompleteArchive() {
  const api = useApi();
  const router = useRouter();
  const mutation = api.useMutation(
    "post",
    "/uploads/archives/tus/{id}/complete",
  );
  return {
    isPending: mutation.isPending,
    complete: (transfer: ArchiveTransfer) => {
      return mutation.mutateAsync(
        { params: { path: { id: transfer.id } } },
        {
          onSuccess: (result) => {
            void transfer.release().catch(() => undefined);
            router.push(`/imports/${result.id}`);
          },
        },
      );
    },
  };
}

export function useArchiveUpload() {
  const { user } = useAuth();
  const { API_URL } = useConfig();
  const completion = useCompleteArchive();
  const transfer = useArchiveTransfer(completion.complete);
  return {
    ...transfer,
    isPending: transfer.sending || completion.isPending,
    upload: (file: File, provider: Provider) => {
      if (!user) return;
      transfer.start(file, {
        owner: user.id,
        provider,
        endpoint: new URL(
          `${API_URL.replace(/\/$/, "")}/uploads/archives/tus/`,
          window.location.href,
        ).href,
      });
    },
  };
}
