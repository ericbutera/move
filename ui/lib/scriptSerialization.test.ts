import { expect, it } from "vitest";
import { serializeScriptValue } from "./scriptSerialization";
import { requestContextFactory } from "../tests/fixtures";

it("escapes inline script markup in request context", () => {
  const context = requestContextFactory.build({
    "x-request-id": "request-</script>",
  });
  const serialized = serializeScriptValue(context);
  expect(serialized).not.toContain("<");
});
