import type { RequestContextHeaders } from "@/lib/trace-context";
import { serializeScriptValue } from "@/lib/scriptSerialization";

export default function RequestContextScript({
  context,
}: {
  context: RequestContextHeaders;
}) {
  return (
    <script
      dangerouslySetInnerHTML={{
        __html: `window.__REQUEST_CONTEXT__=${serializeScriptValue(context)};`,
      }}
    />
  );
}
