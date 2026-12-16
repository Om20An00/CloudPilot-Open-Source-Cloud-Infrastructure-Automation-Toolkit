# Roadmap and good first issues

Good first issues (each is small and self-contained):

1. **SDK: firewalls service**: `client.Firewalls` CRUD + mock endpoints + tests.
2. **SDK: DNS records**: `client.Domains.Records` (A, AAAA, CNAME, MX, TXT).
3. **Terraform: `cloudpilot_volume` resource**: the SDK and mock already support volumes.
4. **Terraform: `cloudpilot_domain_record` resource** (depends on 2).
5. **CLI: `--filter`/`--tag`** on `instance list`.
6. **CLI: shell completion docs** (Cobra generates scripts; document install steps).
7. **SDK: structured logging hook** (`WithLogger(*slog.Logger)`) for request/retry events.
8. **SDK: OpenTelemetry** HTTP transport example (optional).
9. **Provider: acceptance tests** with `terraform-plugin-testing` gated on `TF_ACC=1`.
10. **Provider: registry publishing**: GPG signing + `terraform-registry-manifest.json` in the release workflow.
11. **Mock server: fault injection** flag (random 429/503) to demo retry behaviour.
12. **Provider docs**: generate `docs/` with `tfplugindocs`.

Longer term: instance resize, disks/configs, private networking, VPCs.
