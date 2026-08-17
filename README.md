# rookery-agent-api

The wire contract between the [Rookery](https://github.com/rookerylabs/rookery)
control plane and a [rookery-agent](https://github.com/rookerylabs/rookery-agent).

Types-only, no dependencies: both sides import it so the JSON can never drift.
Bump `Version` on any breaking change.

## Endpoints

Per-unit validate: `POST /v1/units/{name}/validate?scope=<id>` — body is raw unit content, returns `ValidateResult{available, valid, output, generator, issues}` (host generator verdict). See `api.go` path consts.

