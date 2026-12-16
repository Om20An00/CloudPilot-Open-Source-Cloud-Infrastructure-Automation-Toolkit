# Contributing to CloudPilot

Thanks for helping! The whole project runs locally without a cloud account.

```bash
go mod tidy
make build
make test        # must pass, runs with the race detector
make lint        # golangci-lint
```

## Guidelines

- Open an issue first for large changes.
- Add tests for every change. New API behaviour is usually tested with `internal/mockserver` (extend it if the endpoint is missing) or an `httptest` server.
- SDK code must stay dependency-free. Public functions take a `context.Context`.
- Keep `gofmt -s` clean and `go vet ./...` quiet.
- Terraform schema changes: keep read/plan stable (a no-change `plan` after `apply` must show no diff).
- Conventional commit prefixes (`feat:`, `fix:`, `docs:`, `test:`) keep release notes tidy.

## Adding a new resource (checklist)

1. SDK service + types in `sdk/` with tests.
2. Mock endpoints in `internal/mockserver`.
3. CLI commands in `cli/`.
4. Terraform resource in `terraform-provider/resources/` (+ data source if useful), register it in `provider.go`, add lifecycle tests.
5. Example in `examples/terraform/` and a README line.
