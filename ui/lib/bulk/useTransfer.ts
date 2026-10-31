"use client";
import { useEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useConfig } from "../config-context";
import { transfer } from "./transfer";
import { start, type Provider } from "./api";

export function useTransfer(owner: string) {
  const { API_URL } = useConfig();
  const router = useRouter();
  const controller = useRef<AbortController | null>(null);
  const [percentage, setPercentage] = useState(0);
  useEffect(() => () => controller.current?.abort(), []);
  const mutation = useMutation({
    mutationFn: async ({
      file,
      provider,
    }: {
      file: File;
      provider: Provider;
    }) => {
      controller.current?.abort();
      controller.current = new AbortController();
      const id = await transfer(file, {
        owner,
        provider,
        apiURL: API_URL,
        signal: controller.current.signal,
        onProgress: setPercentage,
      });
      await start(API_URL, id, controller.current.signal);
      return id;
    },
    onSuccess: (id) => {
      if (!controller.current?.signal.aborted)
        router.push(`/bulk-imports/${id}`);
    },
  });
  return { mutation, percentage, pause: () => controller.current?.abort() };
}
