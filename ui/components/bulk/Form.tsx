"use client";
import { useState } from "react";
import { useTransfer } from "@/lib/bulk/useTransfer";
import type { Provider } from "@/lib/bulk/api";
import Selection from "./Selection";
import TransferProgress from "./TransferProgress";

export default function Form({ owner }: { owner: string }) {
  const [provider, setProvider] = useState<Provider>("garmin");
  const [file, setFile] = useState<File | null>(null);
  const { mutation, percentage, pause } = useTransfer(owner);
  return (
    <form
      className="space-y-4"
      onSubmit={(event) => {
        event.preventDefault();
        if (file) mutation.mutate({ file, provider });
      }}
    >
      <Selection
        provider={provider}
        setProvider={setProvider}
        setFile={setFile}
        disabled={mutation.isPending}
      />
      <p>The archive contents must match the selected provider.</p>
      <button
        className="btn btn-primary"
        disabled={!file || mutation.isPending}
      >
        Import archive
      </button>
      {mutation.isPending && (
        <TransferProgress percentage={percentage} pause={pause} />
      )}
      {mutation.error && <p role="alert">{mutation.error.message}</p>}
    </form>
  );
}
