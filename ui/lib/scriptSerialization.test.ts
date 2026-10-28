import { expect, it } from "vitest";
import { serializeScriptValue } from "./scriptSerialization";
import { requestContextFactory } from "../tests/fixtures";

it("escapes inline script markup while preserving request-context values", () => {
  const context = requestContextFactory.build({
    "x-request-id": "request-</script>",
  });
  const serialized = serializeScriptValue(context);
  expect(serialized).not.toContain("<");
  expect(JSON.parse(serialized)).toEqual(context);
});
