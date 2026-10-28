import type { RequestContextHeaders } from "@/lib/trace-context";
import type { ApiErrorDetails } from "@/lib/apiErrors";
import { Factory } from "fishery";
import { AUTH_IDENTITY_PATH } from "@/lib/authRoutes";
import { authProfileFactory } from "./auth";
import { appConfigFactory } from "./config";

export const identityRequestURL = () =>
  appConfigFactory.build().API_URL + AUTH_IDENTITY_PATH;

export const identityRequestFactory = Factory.define<RequestInit>(() => ({
  method: "POST",
  body: JSON.stringify(authProfileFactory.build()),
}));

export const privateCacheEntry = {
  key: ["private", "example"],
  value: "first owner's saved data",
} as const;

export const formRequestFactory = Factory.define<RequestInit>(() => {
  const body = new FormData();
  body.append("name", authProfileFactory.build().name ?? "");
  return { method: "POST", body };
});

export const apiErrorFactory = Factory.define<ApiErrorDetails>(() => ({
  message: "Request could not be completed",
}));
export const apiErrorResponseInit = {
  status: 409,
  statusText: "Conflict",
} satisfies ResponseInit;

export const requestContextFactory = Factory.define<RequestContextHeaders>(
  ({ sequence }) => ({ "x-request-id": `request-${sequence}` }),
);
