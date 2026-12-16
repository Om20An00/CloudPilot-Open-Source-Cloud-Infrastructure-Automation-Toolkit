#!/usr/bin/env bash
# Demo: runs the CloudPilot CLI against the bundled mock Linode API.
# No cloud account or API token needed. Run from the repo root: ./scripts/demo.sh
set -euo pipefail
cd "$(dirname "$0")/.."

[ -x bin/cloudpilot ] && [ -x bin/mockserver ] || { echo "Run 'make build' first."; exit 1; }

ADDR=127.0.0.1:8089
./bin/mockserver -addr "$ADDR" -provision-delay 1s >/dev/null 2>&1 &
MOCK_PID=$!
trap 'kill $MOCK_PID 2>/dev/null || true' EXIT
sleep 1

export CLOUDPILOT_TOKEN=demo-token
export CLOUDPILOT_API_URL="http://$ADDR/v4"
CP=./bin/cloudpilot
run() { echo; echo "\$ cloudpilot $*"; $CP "$@"; }

run instance create --region us-east --type g6-nanode-1 --image linode/ubuntu22.04 \
    --label demo-web --tag demo --wait --root-pass 'Demo-Passw0rd!'
run instance create --region eu-west --type g6-standard-1 --label demo-db --tag demo
run instance list
run instance list -o json
run domain create --domain example.com --soa-email admin@example.com
run domain list
run volume create --label demo-data --region us-east --size 20
run volume list
run instance delete 100001 --yes
run instance list
echo; echo "Demo complete. Try 'make mock' in one terminal and 'cloudpilot configure' in another."
