<div align="center">

# ☁️ CloudPilot

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0B1F3A,50:0E7C86,100:6FE3D0&height=220&section=header&text=CloudPilot&fontSize=46&fontColor=ffffff&animation=fadeIn&fontAlignY=35&desc=Go%20%7C%20SDK%20%7C%20CLI%20%7C%20Terraform%20Provider%20%7C%20Cloud%20Infrastructure%20Automation&descAlignY=55&descSize=18" />

<a href="https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=22&pause=1000&color=0E7C86&center=true&vCenter=true&width=700&lines=Cloud+Infrastructure+Automation+Toolkit+in+Go;One+Shared+API+Client%2C+Three+Interfaces;Go+SDK+%2B+Cobra+CLI+%2B+Terraform+Provider;Retries%2C+Pagination%2C+Rate+Limits%2C+Structured+Errors" alt="Typing SVG" />
</a>

<br/>

![Go](https://img.shields.io/badge/Go-1.22+-0B1F3A?style=for-the-badge&logo=go&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-Plugin_Framework-123A5E?style=for-the-badge&logo=terraform&logoColor=white)
![Cobra](https://img.shields.io/badge/Cobra-CLI-0E7C86?style=for-the-badge&logo=go&logoColor=white)
![REST](https://img.shields.io/badge/REST-Linode_API_v4-1A9E9E?style=for-the-badge&logoColor=white)
![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-CI%2FCD-3FB8AF?style=for-the-badge&logo=githubactions&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Optional-0E7C86?style=for-the-badge&logo=docker&logoColor=white)

[![CI](https://img.shields.io/github/actions/workflow/status/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/ci.yml?style=flat-square&label=CI&color=0E7C86)](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/actions)
![GitHub repo size](https://img.shields.io/github/repo-size/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit?style=flat-square&color=0E7C86)
![GitHub last commit](https://img.shields.io/github/last-commit/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit?style=flat-square&color=0E7C86)
[![GitHub stars](https://img.shields.io/github/stars/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit?style=flat-square&color=3FB8AF)](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/stargazers)
[![GitHub forks](https://img.shields.io/github/forks/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit?style=flat-square&color=3FB8AF)](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/fork)
[![Issues](https://img.shields.io/github/issues/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit?style=flat-square&color=1A9E9E)](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/issues)
![PRs Welcome](https://img.shields.io/badge/PRs-welcome-0E7C86?style=flat-square)
![License](https://img.shields.io/badge/license-MIT-0B1F3A?style=flat-square)

### ⚡ **No cloud account needed.** A bundled mock Linode API lets you try everything locally in 3 commands ⬇️

[**⭐ Star**](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit) &nbsp;·&nbsp; [**🍴 Fork**](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/fork) &nbsp;·&nbsp; [**🐛 Report a Bug**](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/issues/new/choose) &nbsp;·&nbsp; [**💡 Request a Feature**](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/issues/new/choose)

</div>

---

## 📑 Table of Contents

[About](#-about-this-project) · [Architecture](#-architecture) · [Demo](#-demo) · [Features](#-features) · [Getting Started](#-getting-started) · [CLI](#-cli) · [Go SDK](#-go-sdk) · [Terraform Provider](#-terraform-provider) · [Testing](#-testing) · [Code Map](#-feature--code-map) · [Design Decisions](#-design-decisions--trade-offs) · [Fork & Contribute](#-fork-clone--contribute) · [Troubleshooting](#-troubleshooting) · [Roadmap](#-roadmap) · [Author](#-author)

---

## 📖 About This Project

**CloudPilot** is an open-source developer toolkit for provisioning, configuring and managing cloud infrastructure on **Linode**. It is built around one idea: write the hard parts (authentication, retries, pagination, error handling) **once**, then expose them three ways:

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
    API["Linode REST API v4<br/>Instances · Domains · Volumes"]
    MOCK["Bundled mock API<br/>in-memory, zero setup"]
  end
```

> **Reading the diagram:** the CLI, the Terraform provider and any Go app all sit on the **same** SDK, so a retry or error-handling fix lands everywhere at once. The mock server speaks the same API shape (pagination, `429`s, field-level validation errors), which is why demos and most tests need no cloud account.

---

## 📸 Demo

Real terminal sessions, captured on **Windows 11 / PowerShell + VS Code**, running the binaries built from this repo against the bundled mock API.

<div align="center">

| ⚙️ Build: 3 binaries from one repo | ✅ Test suite: every package passes |
|:---:|:---:|
| <img src="Demo%20Pics/Screenshot%20(681).png" width="430"/><br/><sub>`bin/` holds the CLI, the mock Linode API and the Terraform provider, plus the provider's `main.go` (Plugin Framework `providerserver`).</sub> | <img src="Demo%20Pics/Screenshot%20(679).png" width="430"/><br/><sub>`go test -count=1 ./...` — SDK, CLI, config, output, password, mock server, provider, data sources, resources and integration tests all `ok`.</sub> |

| 🌐 CLI: domain lifecycle (table + JSON) | 💾 CLI: volume lifecycle + input validation |
|:---:|:---:|
| <img src="Demo%20Pics/Screenshot%20(676).png" width="430"/><br/><sub>`domain get` as key/value and as `-o json`, then `domain delete -y` and an empty `domain list`.</sub> | <img src="Demo%20Pics/Screenshot%20(678).png" width="430"/><br/><sub>`volume create` / `list` / `delete`, command help with global flags, and a clean error for a non-numeric ID.</sub> |

| 🧰 Go SDK: runnable example | 🔧 Terraform: local provider setup |
|:---:|:---:|
| <img src="Demo%20Pics/Screenshot%20(680).png" width="430"/><br/><sub>`go run ./examples/sdk` creates an instance, polls until `running`, lists with pagination, then deletes it.</sub> | <img src="Demo%20Pics/Screenshot%20(682).png" width="430"/><br/><sub>`dev_overrides` points Terraform at the locally built provider, then `terraform apply` starts (no registry needed).</sub> |

| 🚀 Terraform: apply succeeds | 🔍 Terraform: outputs & state |
|:---:|:---:|
| <img src="Demo%20Pics/Screenshot%20(685).png" width="430"/><br/><sub>`Plan: 2 to add` → domain and instance created → data sources read → outputs, with `root_password` marked sensitive.</sub> | <img src="Demo%20Pics/Screenshot%20(686).png" width="430"/><br/><sub>`terraform output` and `terraform state show cloudpilot_instance.web`: id, IPs, region, tags, type and a sensitive `root_pass`.</sub> |

| ♻️ Terraform: idempotent re-plan | 🧹 Terraform: clean destroy |
|:---:|:---:|
| <img src="Demo%20Pics/Screenshot%20(687).png" width="430"/><br/><sub>A second `terraform plan` refreshes state through the provider and reports **No changes**, so Read matches Create.</sub> | <img src="Demo%20Pics/Screenshot%20(690).png" width="430"/><br/><sub>`terraform destroy`: domain and instance destroyed, outputs cleared, `Destroy complete! Resources: 2 destroyed.`</sub> |

</div>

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
![PowerShell](https://skillicons.dev/icons?i=powershell)

</div>

---

## 🚀 Getting Started

### Prerequisites

| Tool | Version | Needed for |
|---|---|---|
| [Go](https://go.dev/dl/) | 1.22+ | Everything |
| [Git](https://git-scm.com/downloads) | any | Cloning |
| [Terraform](https://developer.hashicorp.com/terraform/install) or [OpenTofu](https://opentofu.org/docs/intro/install/) | 1.5+ | Terraform provider demo only |
| `make` | any | Optional shortcuts (plain `go` commands also work) |
| Docker | any | Optional |

No cloud account and no API token are needed to try the project.

### 1. Clone

```bash
git clone https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit.git
cd CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit
```

### 2. Run (3 commands)

```bash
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

On Windows these produce `bin\*.exe`; use `.\bin\cloudpilot.exe` in the commands below.
</details>

| Command | What it does |
|---|---|
| `make test` | Run every test with the race detector |
| `make demo` | CLI demo against the mock API |
| `make tf-demo` | Terraform apply → re-plan → destroy (needs `terraform` or `tofu`) |
| `make mock` | Run the mock Linode API on `:8080` |
| `make lint` | golangci-lint |

### Windows (PowerShell) walkthrough

```powershell
# Terminal 1: start the mock Linode API
.\bin\mockserver.exe

# Terminal 2: point the CLI at it
$env:CLOUDPILOT_TOKEN   = "demo-token"
$env:CLOUDPILOT_API_URL = "http://127.0.0.1:8080/v4"

.\bin\cloudpilot.exe instance create --region us-east --type g6-nanode-1 --label web-1 --tag prod
.\bin\cloudpilot.exe instance list
.\bin\cloudpilot.exe domain create --domain example.com --soa-email admin@example.com
.\bin\cloudpilot.exe volume create --label data --region us-east --size 20
.\bin\cloudpilot.exe instance delete 100001 -y
```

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

Runnable example: `go run ./examples/sdk` (set `CLOUDPILOT_TOKEN` and `CLOUDPILOT_API_URL` first).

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

**Run it locally** (no registry or `terraform init` needed, thanks to `dev_overrides`):

```bash
make tf-demo          # Linux / macOS / Git Bash / WSL
```

<details>
<summary><b>Windows PowerShell: manual steps (as in the demo screenshots)</b></summary>

```powershell
# 1. build, then start the mock API in another terminal: .\bin\mockserver.exe
$binPath = (Resolve-Path .\bin).Path -replace '\\','/'
@"
provider_installation {
  dev_overrides {
    "registry.terraform.io/om20an00/cloudpilot" = "$binPath"
  }
  direct {}
}
"@ | Set-Content .\terraform-dev.tfrc

$env:TF_CLI_CONFIG_FILE = (Resolve-Path .\terraform-dev.tfrc).Path
$env:TF_VAR_api_url     = "http://127.0.0.1:8080/v4"

cd .\examples\terraform
terraform apply -auto-approve
terraform plan            # expect: No changes
terraform destroy -auto-approve
```
</details>

Full example in [`examples/terraform`](examples/terraform).

---

## 🧪 Testing

| Layer | How it's tested |
|---|---|
| **SDK** | `httptest` servers: retries, `429` + `Retry-After`, no-replay-of-POST, pagination, context cancellation, error parsing |
| **CLI** | Real Cobra tree driven in-process against the mock: lifecycle, JSON/table output, confirmations, config precedence |
| **Provider** | CRUD + import lifecycle via Plugin Framework request/response types, validators, replacement rules, provider config, data-source filters |
| **Integration** | End-to-end workflow over real TCP; optional **read-only** live test: `CLOUDPILOT_LIVE_TOKEN=… go test ./tests -run Live -v` |
| **Terraform e2e** | apply → no-op re-plan → in-place update → drift recreate → import → destroy, via the real plugin protocol |

```bash
make test             # or: go test -race -count=1 ./...
```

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

<details>
<summary><b>📁 Repository layout</b></summary>

```
CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/
├── sdk/                    Go SDK (package linode)
├── cli/                    Cobra commands
├── terraform-provider/     provider.go · resources/ · datasources/
├── cmd/                    cloudpilot · mockserver · terraform-provider-cloudpilot
├── internal/               config · output · password · mockserver
├── examples/               sdk/ · terraform/
├── tests/                  integration tests
├── scripts/                demo.sh · terraform-demo.sh
├── docs/                   ROADMAP.md · RESUME_NOTES.md
├── Demo Pics/              README screenshots
└── .github/workflows/      ci.yml · release.yml
```
</details>

---

## 🌱 Design Decisions & Trade-offs

- **Why never retry a POST on a server error?** The request may have already succeeded. Replaying it could create a duplicate server. POSTs are retried only on `429`, where the API rejected the request.
- **Why one shared SDK?** CLI, provider and apps inherit the same retry and error behaviour, so there is a single place to fix and test.
- **Why generics for pagination?** One `Page[T]` / `listAll[T]` implementation serves every collection instead of copy-pasted loops.
- **Why save state *before* waiting for `running`?** If the wait times out, the instance is already tracked, so Terraform never orphans a billable server.
- **Why a mock server?** Deterministic tests and zero-setup demos, with no cost and no flaky network. The optional live test covers real-API drift.
- **Known simplifications:** the mock covers only the API subset used here; provider acceptance tests (`terraform-plugin-testing`) and Registry publishing (signed releases) are on the roadmap.

---

## 🍴 Fork, Clone & Contribute

Contributions of every size are welcome: bug fixes, docs, new resources, tests.

```bash
# 1. Fork the repo on GitHub (button above), then clone YOUR fork
git clone https://github.com/<your-username>/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit.git
cd CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit

# 2. Track the original repo so you can pull in updates
git remote add upstream https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit.git
git fetch upstream && git merge upstream/main

# 3. Create a branch
git checkout -b feat/my-change

# 4. Make changes, then verify
go mod tidy && make test && make lint

# 5. Commit and push
git commit -am "feat: describe your change"
git push origin feat/my-change
```

Then open a **Pull Request** from your branch.

**Before opening a PR**

- [ ] `go test -race ./...` passes and new behaviour has tests
- [ ] `gofmt -s -w .` and `go vet ./...` are clean
- [ ] Terraform changes keep `plan` stable (no diff after `apply`)
- [ ] Docs / examples updated if behaviour changed

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the "adding a new resource" checklist, and [`docs/ROADMAP.md`](docs/ROADMAP.md) for **good first issues**. Found a bug or have an idea? [Open an issue](https://github.com/Om20An00/CloudPilot-Open-Source-Cloud-Infrastructure-Automation-Toolkit/issues/new/choose).

> 🔐 **Security:** never commit API tokens, `terraform.tfstate` or `terraform-dev.tfrc` (all git-ignored). To report a vulnerability, please open a private security advisory instead of a public issue.

---

## 🧯 Troubleshooting

- **`missing go.sum entry`** → run `go mod tidy` once.
- **`no API token found`** → run `cloudpilot configure`, or set `CLOUDPILOT_TOKEN`.
- **`401` from the CLI against the mock** → set both `CLOUDPILOT_API_URL=http://127.0.0.1:8080/v4` and any non-empty token.
- **Port 8080 busy** → `./bin/mockserver -addr 127.0.0.1:8081` and update the URL.
- **`make` not found on Windows** → use the plain `go build` commands above, or install `make` via Chocolatey / Git Bash.
- **`make tf-demo` fails** → install [Terraform](https://developer.hashicorp.com/terraform/install) or OpenTofu. On Windows, use the PowerShell steps above.
- **"Provider development overrides are in effect" warning** → expected. It confirms Terraform is using your locally built provider.

---

## 🔮 Roadmap

- [ ] `cloudpilot_volume` and DNS-record resources
- [ ] Firewalls service in SDK + CLI + provider
- [ ] Provider acceptance tests with `terraform-plugin-testing`
- [ ] Signed releases + Terraform Registry publishing
- [ ] Structured logging hook (`slog`) and OpenTelemetry transport
- [ ] Mock-server fault injection to demo retries

More in [`docs/ROADMAP.md`](docs/ROADMAP.md).

---

## 👤 Author

**Om** · [@Om20An00](https://github.com/Om20An00)

The SDK, CLI, Terraform provider, mock API, tests and CI in this repository were designed and built end to end as an independent, hands-on project.

<div align="center">

**If CloudPilot helped you, please consider giving it a ⭐**

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:0B1F3A,50:0E7C86,100:6FE3D0&height=100&section=footer" />

</div>