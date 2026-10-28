"use client";

import { Suspense } from "react";
import Layout from "../../components/Layout";
import OIDCSignIn from "../../components/auth/OIDCSignIn";

export default function LoginPage() {
  return (
    <Suspense>
      <Layout>
        <OIDCSignIn />
      </Layout>
    </Suspense>
  );
}
