# Typed request extractors

- Extract trusted, typed inputs before a handler runs. `With` adapts one input; `With2` adapts two separate typed parameters.
- Keep composition beside the handler implementation; routers only register named handlers.
- `Submission` binds `ImportParams` for both POST and GET. The upload ID stays route-only; `allow_duplicates` is a normal import parameter. Owner identity is extracted separately.
- See [handler composition](../upload_handler.go) and [route registration](../upload_routes.go).
