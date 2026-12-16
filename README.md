<div align="center">

# ☁️ CloudPilot

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0B1F3A,50:0E7C86,100:6FE3D0&height=220&section=header&text=CloudPilot&fontSize=46&fontColor=ffffff&animation=fadeIn&fontAlignY=35&desc=Go%20%7C%20SDK%20%7C%20CLI%20%7C%20Terraform%20Provider%20%7C%20Akamai%20Cloud%20(Linode)&descAlignY=55&descSize=18" />

<a href="https://github.com/om20an00/cloudpilot">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=22&pause=1000&color=0E7C86&center=true&vCenter=true&width=700&lines=Cloud+Infrastructure+Automation+Toolkit+in+Go;One+Shared+API+Client%2C+Three+Interfaces;Go+SDK+%2B+Cobra+CLI+%2B+Terraform+Provider;Retries%2C+Pagination%2C+Rate+Limits%2C+Structured+Errors" alt="Typing SVG" />
</a>

<br/>

![Go](https://img.shields.io/badge/Go-1.22+-0B1F3A?style=for-the-badge&logo=go&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-Plugin_Framework-123A5E?style=for-the-badge&logo=terraform&logoColor=white)
![Cobra](https://img.shields.io/badge/Cobra-CLI-0E7C86?style=for-the-badge&logo=go&logoColor=white)
![REST](https://img.shields.io/badge/REST-Linode_API_v4-1A9E9E?style=for-the-badge&logo=akamai&logoColor=white)
![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-CI%2FCD-3FB8AF?style=for-the-badge&logo=githubactions&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Optional-0E7C86?style=for-the-badge&logo=docker&logoColor=white)

![CI](https://img.shields.io/github/actions/workflow/status/om20an00/cloudpilot/ci.yml?style=flat-square&label=CI&color=0E7C86)
![GitHub repo size](https://img.shields.io/github/repo-size/om20an00/cloudpilot?style=flat-square&color=0E7C86)
![GitHub last commit](https://img.shields.io/github/last-commit/om20an00/cloudpilot?style=flat-square&color=0E7C86)
![GitHub stars](https://img.shields.io/github/stars/om20an00/cloudpilot?style=flat-square&color=3FB8AF)
![License](https://img.shields.io/badge/license-MIT-0B1F3A?style=flat-square)

### ⚡ **No cloud account needed.** A bundled mock Linode API lets you try everything locally in 3 commands ⬇️

</div>

---

## 📖 About This Project

**CloudPilot** is an open-source developer toolkit for provisioning, configuring and managing cloud infrastructure on **Akamai Cloud (Linode)**. It is built around one idea: write the hard parts (authentication, retries, pagination, error handling) **once**, then expose them three ways:

- 🧰 a reusable **Go SDK** for your own applications,
- ⌨️ a **CLI** for humans and shell scripts,
- 🏗️ a **Terraform provider** for infrastructure as code.

> 🧠 **Author's note:** The SDK, CLI, provider, in-memory mock API, test suite and CI pipeline were designed as a hands-on deep dive into how production-grade infrastructure tooling handles failure: rate limits, flaky networks, partial failures, drift and state.

---

## 🏗️ Architecture

```mermaid
flowchart TB
  DEV(["Developer"])

  subgraph FRONT["Interfaces"]
    direction LR
    CLI["CLI — Cobra<br/>instance · domain · volume"]
    TF["Terraform Provider<br/>Plugin Framework"]
    APP["Your Go application"]
  end

  DEV --> CLI
  DEV --> TF
  DEV --> APP

  subgraph SDK["Go SDK — package linode"]
    direction LR
    AUTH["Auth"]
    RETRY["Retry + backoff + jitter"]
    RATE["Rate-limit handling"]
    PAGE["Generic pagination"]
    ERR["Structured errors"]
  end

  CLI --> SDK
  TF --> SDK
  APP --> SDK

  SDK ==>|HTTPS · Bearer token| API
  SDK -.local dev and tests.-> MOCK

  subgraph TARGETS["Backends"]
    direction LR
    API["Akamai Cloud / Linode API v4<br/>Instances · Domains · Volumes"]
    MOCK["Bundled mock API<br/>in-memory, zero setup"]
  end
```

> **Reading the diagram:** the CLI, the Terraform provider and any Go app all sit on the **same** SDK, so a retry or error-handling fix lands everywhere at once. The mock server speaks the same API shape (pagination, `429`s, field-level validation errors), which is why demos and most tests need no cloud account.

---

## 🎬 Demo

Real output from `make demo` (the CLI against the bundled mock API):

```console
$ cloudpilot instance create --region us-east --type g6-nanode-1 \
      --image linode/ubuntu22.04 --label demo-web --tag demo --wait
Waiting for instance 100001 to be running...
ID:           100001
Label:        demo-web
Status:       running
Region:       us-east
Type:         g6-nanode-1
IPv4:         172.105.150.2
...

$ cloudpilot instance list
ID      LABEL     STATUS   REGION   TYPE           IPV4            TAGS
100001  demo-web  running  us-east  g6-nanode-1    172.105.150.2   demo
100002  demo-db   running  eu-west  g6-standard-1  172.105.150.3   demo

$ cloudpilot instance delete 100001
Permanently delete instance 100001 (demo-web)? [y/N]: y
Deleted instance 100001
```

Terraform, through the real plugin protocol (`make tf-demo`):

```console
== apply     →  Apply complete! Resources: 2 added, 0 changed, 0 destroyed.
== plan      →  No changes. Your infrastructure matches the configuration.
== destroy   →  Destroy complete! Resources: 2 destroyed.
```

---

## ✨ Features

| Component | What's Implemented |
|---|---|
| **Go SDK** | Bearer-token auth, context on every call, typed responses, instances / domains / volumes / profile, `WaitForStatus` polling, generic `Page[T]` pagination, functional options. **Zero third-party dependencies.** |
| **Resilience** | Exponential backoff with jitter on network errors, `429`, `500/502/503/504`. Honors `Retry-After`. Retries are cancelable via `context`. **POST is never replayed on 5xx/network errors**, so a retry can't create two servers. |
| **Errors** | Every non-2xx becomes a `*linode.APIError` with status, field-level reasons and `Retry-After`. Helpers: `IsNotFound`, `IsUnauthorized`, `IsRateLimited`, `IsValidation`. |
| **CLI** | Cobra commands for instance / domain / volume lifecycle, `table` or `json` output, config file (`0600`) + env vars + flags, token verification in `configure`, interactive confirmation before deletes, clean stdout for scripting. |
| **Terraform Provider** | `cloudpilot_instance`, `cloudpilot_domain` resources; `cloudpilot_instance`, `cloudpilot_instances`, `cloudpilot_domain` data sources; **import**, plan-time validation, diagnostics, drift detection, sensitive-secret handling. Built on the **HashiCorp Plugin Framework**. |
| **Mock Linode API** | In-memory server with pagination, auth, validation errors and instance provisioning delay. Powers the demos and most tests. |
| **Testing** | 50+ tests: `httptest` unit tests, CLI driven in-process, provider CRUD + import lifecycle, validators, end-to-end integration, optional read-only live test. |
| **CI/CD** | GitHub Actions: tests with `-race` + coverage, golangci-lint, Terraform end-to-end job; GoReleaser release workflow for binaries. |

---

## 🛠️ Tech Stack

<div align="center">

![Go](https://skillicons.dev/icons?i=go)
![Terraform](https://skillicons.dev/icons?i=terraform)
![Docker](https://skillicons.dev/icons?i=docker)
![GitHub Actions](https://skillicons.dev/icons?i=githubactions)
![Linux](https://skillicons.dev/icons?i=linux)
![Bash](https://skillicons.dev/icons?i=bash)

</div>

---

## 🚀 Run It (3 Commands)

**Requirements:** Go 1.22+. That's it. No cloud account, no token.

```bash
git clone https://github.com/om20an00/cloudpilot.git
cd cloudpilot
go mod tidy          # 1. download dependencies, create go.sum (one time)
make build           # 2. build CLI + mock server + Terraform provider into ./bin
make demo            # 3. live CLI demo against the local mock API
```

<details>
<summary><b>No <code>make</code> (e.g. Windows)? Use plain Go.</b></summary>

```bash
go mod tidy
go build -o bin/cloudpilot ./cmd/cloudpilot
go build -o bin/mockserver ./cmd/mockserver
go build -o bin/terraform-provider-cloudpilot ./cmd/terraform-provider-cloudpilot
go test ./...
```
</details>

| Command | What it does |
|---|---|
| `make test` | Run every test with the race detector |
| `make demo` | CLI demo against the mock API |
| `make tf-demo` | Terraform apply → re-plan → destroy (needs `terraform` or `tofu`) |
| `make mock` | Run the mock Linode API on `:8080` |
| `make lint` | golangci-lint |

---

## ⌨️ CLI

```bash
# Against the mock (terminal 1: ./bin/mockserver)
export CLOUDPILOT_TOKEN=demo-token CLOUDPILOT_API_URL=http://127.0.0.1:8080/v4

# Against real Linode: store a verified token once
./bin/cloudpilot configure

./bin/cloudpilot instance create --region us-east --type g6-nanode-1 \
    --image linode/ubuntu22.04 --label web-1 --tag prod --wait
./bin/cloudpilot instance list -o json
./bin/cloudpilot instance update 100001 --label web-renamed
./bin/cloudpilot instance shutdown 100001
./bin/cloudpilot instance delete 100001            # asks first (-y to skip)
./bin/cloudpilot domain create --domain example.com --soa-email admin@example.com
./bin/cloudpilot volume list
```

**Config precedence:** flags › environment › config file. Env vars: `CLOUDPILOT_TOKEN` (or `LINODE_TOKEN`), `CLOUDPILOT_API_URL`, `CLOUDPILOT_OUTPUT`, `CLOUDPILOT_CONFIG`.

---

## 🧰 Go SDK

```go
client := linode.NewClient(os.Getenv("LINODE_TOKEN"))

instance, err := client.Instances.Create(ctx, &linode.CreateInstanceRequest{
    Region:   "us-east",
    Type:     "g6-nanode-1",
    Image:    "linode/ubuntu22.04",
    RootPass: password,
})
if linode.IsRateLimited(err) { /* already retried with backoff */ }

ready, err := client.Instances.WaitForStatus(ctx, instance.ID,
    linode.InstanceStatusRunning, 5*time.Minute, 3*time.Second)

all, err := client.Instances.ListAll(ctx) // follows pagination automatically
```

Runnable example: `go run ./examples/sdk`.

---

## 🏗️ Terraform Provider

```hcl
terraform {
  required_providers {
    cloudpilot = { source = "om20an00/cloudpilot" }
  }
}

provider "cloudpilot" {
  token = var.api_token   # or CLOUDPILOT_TOKEN / LINODE_TOKEN
}

resource "cloudpilot_instance" "web" {
  label  = "production-web"
  region = "us-east"
  type   = "g6-nanode-1"
  image  = "linode/ubuntu22.04"
  tags   = ["production", "web"]
}
```

| Behaviour | Detail |
|---|---|
| **Wait for ready** | `apply` waits until the instance is `running` |
| **In-place vs replace** | `label`, `tags` update in place; `region`, `type`, `image` replace |
| **Secrets** | `root_pass` generated if omitted, stored as **sensitive** state; handled safely after import |
| **Import** | `terraform import cloudpilot_instance.web <id>` / `cloudpilot_domain.site <id>` |
| **Drift** | Resources deleted out-of-band are detected and re-planned for creation |
| **Validation** | Labels, domain names, emails, zone types checked at plan time with attribute-level diagnostics |

Try it locally with `make tf-demo` (uses `dev_overrides`, so no registry or `init` needed). Full example in [`examples/terraform`](examples/terraform).

---

## 🧪 Testing

| Layer | How it's tested |
|---|---|
| **SDK** | `httptest` servers: retries, `429` + `Retry-After`, no-replay-of-POST, pagination, context cancellation, error parsing |
| **CLI** | Real Cobra tree driven in-process against the mock: lifecycle, JSON/table output, confirmations, config precedence |
| **Provider** | CRUD + import lifecycle via Plugin Framework request/response types, validators, replacement rules, provider config, data-source filters |
| **Integration** | End-to-end workflow over real TCP; optional **read-only** live test: `CLOUDPILOT_LIVE_TOKEN=… go test ./tests -run Live -v` |
| **Terraform e2e** | apply → no-op re-plan → in-place update → drift recreate → import → destroy, via the real plugin protocol (OpenTofu) |

---

## 🧭 Feature → Code Map

| Topic | Implementation |
|---|---|
| Auth, options, HTTP transport | `sdk/client.go` |
| Retry, backoff, `Retry-After` | `sdk/client.go` (`do`, `backoff`, `shouldRetry`) |
| Pagination (generics) | `sdk/pagination.go` |
| Structured errors | `sdk/errors.go` |
| Services | `sdk/instances.go`, `domains.go`, `volumes.go`, `profile.go` |
| CLI commands | `cli/*.go`, entry point `cmd/cloudpilot` |
| Config + output formats | `internal/config`, `internal/output` |
| Provider + resources + data sources | `terraform-provider/`, `terraform-provider/resources`, `terraform-provider/datasources` |
| Mock Linode API | `internal/mockserver`, `cmd/mockserver` |
| CI / release | `.github/workflows/`, `.goreleaser.yml` |

---

## 📁 Repository Layout

```
cloudpilot/
├── sdk/                    Go SDK (package linode)
├── cli/                    Cobra commands
├── terraform-provider/     provider.go · resources/ · datasources/
├── cmd/                    cloudpilot · mockserver · terraform-provider-cloudpilot
├── internal/               config · output · password · mockserver
├── examples/               sdk/ · terraform/
├── tests/                  integration tests
├── scripts/                demo.sh · terraform-demo.sh
├── docs/                   ROADMAP.md · RESUME_NOTES.md
└── .github/workflows/      ci.yml · release.yml
```

---

## 🌱 Design Decisions & Trade-offs

- **Why never retry a POST on a server error?** The request may have already succeeded. Replaying it could create a duplicate server. POSTs are retried only on `429`, where the API rejected the request.
- **Why one shared SDK?** CLI, provider and apps inherit the same retry and error behaviour, so there is a single place to fix and test.
- **Why generics for pagination?** One `Page[T]` / `listAll[T]` implementation serves every collection instead of copy-pasted loops.
- **Why save state *before* waiting for `running`?** If the wait times out, the instance is already tracked, so Terraform never orphans a billable server.
- **Why a mock server?** Deterministic tests and zero-setup demos, with no cost and no flaky network. The optional live test covers real-API drift.
- **Known simplifications:** the mock covers only the API subset used here; provider acceptance tests (`terraform-plugin-testing`) and Registry publishing (signed releases) are on the roadmap.

---

## 🧯 Troubleshooting

- **`missing go.sum entry`** → run `go mod tidy` once.
- **`no API token found`** → run `cloudpilot configure`, or set `CLOUDPILOT_TOKEN`.
- **`401` from the CLI against the mock** → set both `CLOUDPILOT_API_URL=http://127.0.0.1:8080/v4` and any non-empty token.
- **Port 8080 busy** → `./bin/mockserver -addr 127.0.0.1:8081` and update the URL.
- **`make tf-demo` fails** → install [Terraform](https://developer.hashicorp.com/terraform/install) or OpenTofu. On Windows, run it from Git Bash or WSL.

---

## 🔮 Roadmap

- [ ] `cloudpilot_volume` and DNS-record resources
- [ ] Firewalls service in SDK + CLI + provider
- [ ] Provider acceptance tests with `terraform-plugin-testing`
- [ ] Signed releases + Terraform Registry publishing
- [ ] Structured logging hook (`slog`) and OpenTelemetry transport
- [ ] Mock-server fault injection to demo retries

More in [`docs/ROADMAP.md`](docs/ROADMAP.md). Contributions welcome: [`CONTRIBUTING.md`](CONTRIBUTING.md).

---

## 👤 Author

**Om**: [@om20an00](https://github.com/om20an00)

The SDK, CLI, Terraform provider, mock API, tests and CI in this repository were designed and built end to end as an independent, hands-on project.

<div align="center">

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0B1F3A,50:0E7C86,100:6FE3D0&height=100&section=footer" />

</div>