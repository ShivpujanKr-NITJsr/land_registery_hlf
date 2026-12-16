#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NETWORK_DIR="${ROOT_DIR}/network"

cd "${ROOT_DIR}"

echo "Checking Docker daemon..."
docker info --format "{{.ServerVersion}}"

echo "=== [1/3] Resetting existing containers, volumes, and generated network artifacts ==="
docker compose down --volumes --remove-orphans
rm -rf "${NETWORK_DIR}/crypto-config" "${NETWORK_DIR}/channel-artifacts"

echo "=== [2/3] Building images and starting full stack (auto-generates crypto, joins channel, deploys chaincode) ==="
docker compose up -d --build

echo "=== [3/3] Current service status ==="
docker compose ps

echo ""
echo "Bootstrap complete! Open http://localhost:3000"
