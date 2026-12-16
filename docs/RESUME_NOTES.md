# Resume and interview notes

Your bullets, mapped to the code that backs each claim, plus talking points.

## 1. "Reusable Go SDK … authentication, pagination, retry mechanisms, structured error handling"

| Claim | Where | Talking point |
|---|---|---|
| Authentication | `sdk/client.go` (`NewClient`, bearer token) | Functional options (`WithBaseURL`, `WithRetry`, `WithHTTPClient`) |
| Retries | `sdk/client.go` (`do`, `backoff`, `shouldRetry`) | Exponential backoff + jitter; honors `Retry-After`; **POST is never replayed on 5xx/network errors** (avoids duplicate servers) |
| Pagination | `sdk/pagination.go` | Go generics: `Page[T]`, `listAll[T]` shared by all services |
| Structured errors | `sdk/errors.go` | `*APIError` with field reasons; `errors.As`; `IsNotFound/IsRateLimited/...` |
| Context | every method | Cancellation also interrupts backoff sleeps (`TestContextCancellationStopsRetries`) |

## 2. "CLI using Cobra … configurable output formats"

`cli/*.go`: instance/domain/volume lifecycle, `-o table|json`, `configure` (verifies the token, hidden input, 0600 file), precedence flags > env > file, delete confirmation, clean stdout for scripting. Tests drive the whole command tree in-process (`cli/cli_test.go`).

## 3. "Custom Terraform Provider using the HashiCorp Plugin Framework … state management and CRUD"

`terraform-provider/`: 2 resources, 3 data sources, import, plan modifiers (`UseStateForUnknown`, `RequiresReplace`, custom `RequiresReplaceIf`), validators, diagnostics. Good stories:

- **Drift handling:** `Read` removes resources that vanished so the next plan recreates them.
- **Secrets the API never returns** (`root_pass`): generated, stored as sensitive state, and handled after import without a spurious diff or forced replacement.
- **Null vs empty** (`stringOrNull`, `setFromStrings`) to avoid "inconsistent result after apply".
- **Partial failure:** state is saved right after create, *before* waiting for `running`, so a timeout doesn't orphan a billable server.

## 4. "Automated unit and integration tests … HTTP mocking … linting and CI via GitHub Actions"

~50 tests across `sdk`, `cli`, `terraform-provider`, `internal`, `tests`; `httptest` plus a purpose-built in-memory API (`internal/mockserver`). `.github/workflows/ci.yml`: tests with `-race`, golangci-lint, and a Terraform end-to-end job.

## Be ready to say honestly

- The mock server mirrors the subset of the Linode API v4 used here; the project was verified against it (including a full Terraform/OpenTofu apply/import/destroy cycle). Run the optional live read-only test (`CLOUDPILOT_LIVE_TOKEN`) against your own account before the interview and be able to say you did.
- Provider acceptance tests with `terraform-plugin-testing` are a roadmap item; current provider tests exercise CRUD through the framework's request/response types.
- To publish to the Terraform Registry you'd add GPG-signed releases (roadmap #10).

## Suggested next steps to make it yours

1. Create the GitHub repo `om20an00/cloudpilot`, push, commit the generated `go.sum`, confirm CI is green.
2. Create a free Linode account and run `cloudpilot configure` + one real instance lifecycle (delete it after!).
3. Open 3-4 issues from `docs/ROADMAP.md` and implement one (e.g. the `cloudpilot_volume` resource); this is your "meaningful issues / contributions" story.
4. Tag `v0.1.0` to produce release binaries via GoReleaser.
