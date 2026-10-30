"use client";

import { useSearchParams } from "next/navigation";
import { GATEWAY_LOGIN_PATH } from "@/lib/authRoutes";
import { useConfig } from "@/lib/config-context";

export default function OIDCSignIn() {
  const params = useSearchParams();
  const { OIDC_PROVIDER_NAME } = useConfig();
  return (
    <section className="mx-auto my-12 w-full max-w-lg rounded-2xl border border-base-300 bg-base-100 p-6 shadow-sm">
      <h1 className="text-3xl font-semibold">Sign in or sign up</h1>
      {params.get("error") ? (
        <p role="alert" className="mt-4 text-error">
          Sign-in could not be completed. Please try again.
        </p>
      ) : null}
      <a href={GATEWAY_LOGIN_PATH} className="btn btn-primary mt-6">
        Continue{OIDC_PROVIDER_NAME ? ` with ${OIDC_PROVIDER_NAME}` : ""}
      </a>
    </section>
  );
}
