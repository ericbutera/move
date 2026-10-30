# UI fixtures

- Use [Fishery](https://github.com/thoughtbot/fishery) factories from this directory; defaults use the application types.
- Build fresh records inside each test or its beforeEach; shared setup resets deterministic sequences.
- Override only fields relevant to the behavior; keep expected UI text/assertions in the test.
- Put fetch, browser and render doubles in adjacent helpers; add domain factories when their real models exist.
- Use shared request readers, deferred promises and hook/screen setup instead of repeating protocol objects or provider wiring. Keep application actions, assertions and scenario transitions in each test.
- Split cases that assert independent behaviors; table-test equivalent input cases. Avoid helpers that execute an entire scenario or conceal its expected outcome.

```ts
import { authProfileFactory } from "@/tests/fixtures";

const profile = authProfileFactory.build({ name: "Ada" });
const [first, second] = authProfileFactory.buildList(2);
```
