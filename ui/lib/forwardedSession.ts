// This is a request hint for UI routing, never proof of authentication.
// Go verifies the forwarded token before returning any private API data.
export function hasForwardedSession(headers: Pick<Headers, "get">) {
  return Boolean(headers.get("x-forwarded-access-token")?.trim());
}
