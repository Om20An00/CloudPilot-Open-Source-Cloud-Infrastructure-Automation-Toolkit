#!/usr/bin/env bash
# Demo: applies examples/terraform with the locally built provider against the
# bundled mock API. Requires `terraform` or `tofu` on your PATH.
# Run from the repo root: ./scripts/terraform-demo.sh
set -euo pipefail
cd "$(dirname "$0")/.."

[ -x bin/terraform-provider-cloudpilot ] || { echo "Run 'make build' first."; exit 1; }

if command -v terraform >/dev/null 2>&1; then TF=terraform; HOST=registry.terraform.io
elif command -v tofu >/dev/null 2>&1; then TF=tofu; HOST=registry.opentofu.org
else echo "Install Terraform (https://developer.hashicorp.com/terraform/install) or OpenTofu first."; exit 1; fi

WORK=$(mktemp -d)
ADDR=127.0.0.1:8088
./bin/mockserver -addr "$ADDR" -provision-delay 1s >/dev/null 2>&1 &
MOCK_PID=$!
trap 'kill $MOCK_PID 2>/dev/null || true; rm -rf "$WORK"' EXIT
sleep 1

# Use the locally built provider instead of downloading one (no `init` needed).
cat > "$WORK/dev.tfrc" <<RC
provider_installation {
  dev_overrides {
    "$HOST/om20an00/cloudpilot" = "$PWD/bin"
  }
  direct {}
}
RC
cp examples/terraform/main.tf "$WORK/"
export TF_CLI_CONFIG_FILE="$WORK/dev.tfrc" TF_VAR_api_url="http://$ADDR/v4" TF_IN_AUTOMATION=1
cd "$WORK"

echo "== $TF apply";   $TF apply -auto-approve
echo "== $TF plan (should report no changes)"; $TF plan
echo "== $TF destroy"; $TF destroy -auto-approve
