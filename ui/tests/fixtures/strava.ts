import { Factory } from "fishery";
import type { components } from "@/lib/openapi";

export const stravaStatusFactory = Factory.define<
  components["schemas"]["ConnectionStatus"]
>(() => ({
  available: true,
  disconnecting: false,
  connection: null,
}));
