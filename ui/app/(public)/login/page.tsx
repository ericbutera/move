import { Suspense } from "react";
import OIDCSignIn from "@/components/auth/OIDCSignIn";

export default function LoginPage() {
  return (
    <Suspense>
      <OIDCSignIn />
    </Suspense>
  );
}
