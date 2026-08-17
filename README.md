# Anneal Envelope

Anneal Envelope is a Go HTTP service used by materials lab operators to assess whether a submitted heat-treatment curve stays inside the approved envelope for a metal alloy. It keeps an in-memory history of accepted profiles so an operator can review the latest completed assessments during a lab run.

## Capabilities

- Submit an anneal profile and evaluate its ramp rate and peak temperature against an alloy recipe.
- Normalize profile metadata and reject malformed point sequences before thermal evaluation.
- Resolve supported alloy recipes and return an explicit response for unknown materials.
- Review the in-memory history of accepted assessments.

## Layout

- `cmd/annealenveloped`: HTTP server entry point.
- `internal/domain`: shared anneal profile, recipe, assessment, and error types.
- `internal/recipe`: supported alloy recipe catalog.
- `internal/profile`: input normalization and point-sequence validation.
- `internal/evaluator`: ramp-rate and temperature-envelope evaluation.
- `internal/audit`: in-memory accepted-assessment history.
- `internal/service`: orchestration across normalization, recipe resolution, evaluation, and history.
- `internal/httpapi`: JSON HTTP endpoints.

## Run

```bash
go run ./cmd/annealenveloped
```

The server listens on `:8092` by default. Set `ANNEAL_ENVELOPE_ADDR` to use another address.

```bash
curl -s http://localhost:8092/healthz
curl -s -X POST http://localhost:8092/v1/assessments \
  -H 'Content-Type: application/json' \
  -d '{"id":"run-7","alloy":"in718","operator":"lab-a","points":[{"minute":0,"celsius":20},{"minute":30,"celsius":300}]}'
curl -s http://localhost:8092/v1/history
```

## Verify

```bash
go build ./...
go test ./...
```
