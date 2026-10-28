import { Factory } from "fishery";
import type { AuthProfile, useAuth } from "@/lib/auth";

export type SignedInUser = NonNullable<ReturnType<typeof useAuth>["user"]>;

export const authProfileFactory = Factory.define<AuthProfile>(
  ({ sequence }) => ({
    pid: `00000000-0000-4000-8000-${String(sequence).padStart(12, "0")}`,
    email: `rider-${sequence}@example.test`,
    name: `Rider ${sequence}`,
    verified: true,
    is_admin: false,
  }),
);

export const authUserFactory = Factory.define<SignedInUser>(() => {
  const profile = authProfileFactory.build();
  return { ...profile, id: profile.pid };
});
