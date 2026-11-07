import createClient from "openapi-fetch";
import { headers } from "next/headers";
import { notFound } from "next/navigation";
import { apiBaseUrls } from "./serverApi";
import type { paths } from "./openapi";

export async function requireAdmin() {
  const incoming = await headers();
  const forwarded = new Headers();
  for (const name of ["authorization", "x-forwarded-access-token"]) {
    const value = incoming.get(name);
    if (value) forwarded.set(name, value);
  }
  const client = createClient<paths>({
    baseUrl: apiBaseUrls()[0],
    headers: forwarded,
    cache: "no-store",
  });
  const { data } = await client.POST("/auth/identity");
  if (!data?.is_admin) notFound();
}
