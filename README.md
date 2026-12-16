# Hyperledger Fabric Land Registry & Tokenization Platform

A full-stack Land Registry & Tokenization application built on **Hyperledger Fabric 2.5**, **Go microservices**, **MariaDB**, **KeyDB**, and a **React + TypeScript** web portal, packaged so anyone can clone and run the entire stack with a single `docker compose` command.

---

## Architecture & Services

| Component | Service Name | URL / Port |
| --- | --- | --- |
| Web Portal (React + Nginx) | `frontend` | http://localhost:3000 |
| Customer API (Go) | `customer-service` | http://localhost:8081 |
| State Government API (Go) | `state-service` | http://localhost:8082 |
| Land Operator API (Go) | `operator-service` | http://localhost:8083 |
| Payment Gateway API (Go, Mock) | `payment-service` | http://localhost:8084 |
| Customer MariaDB | `customer-mariadb` | `localhost:3307` |
| State MariaDB | `state-mariadb` | `localhost:3308` |
| Operator MariaDB | `operator-mariadb` | `localhost:3309` |
| Payment MariaDB | `payment-mariadb` | `localhost:3310` |
| KeyDB Cache | `keydb` | `localhost:6379` |
| Fabric Orderer (`OrdererMSP`) | `orderer.land.com` | `localhost:7050`, `localhost:7053` |
| StateGov Peer (`StateGovMSP`) | `peer0.stategov.land.com` | `localhost:7051`, `localhost:7052` |
| LandOperator Peer (`LandOperatorMSP`) | `peer0.operator.land.com` | `localhost:9051`, `localhost:9052` |
| StateGov CouchDB | `couchdb.stategov` | `localhost:5984` |
| LandOperator CouchDB | `couchdb.operator` | `localhost:6984` |
| One-shot Init & Channel/Chaincode Setup | `fabric-init`, `fabric-setup` | Runs automatically & exits `0` |
| Fabric CLI | `fabric-cli` | Interactive container (`docker exec`) |

---

## Prerequisites

You only need:
1. **Git**
2. **Docker Desktop** (Windows/macOS, with the **Linux containers** engine running) or **Docker Engine + Docker Compose v2** (Linux)
3. **Internet access** on the first run (to pull Docker images and download Go/npm packages)

> You do **not** need Go or Node.js installed on your machine unless you want to run VS Code local Go debugging.

---

## Quick Start (Beginner Friendly)

### 1. Clone the repository
```bash
git clone https://github.com/ShivpujanKr-NITJsr/land_registery_hlf.git
cd land_registery_hlf
```

### 2. Verify Docker is running
Make sure Docker Desktop is open and healthy before continuing:
```bash
docker --version
docker compose version
docker info
```
*(If `docker info` fails on Windows, start **Docker Desktop** and wait until the status says **Engine running**.)*

### 3. Start the full stack (One Command)
```bash
docker compose up -d --build
```
*(Or run `docker compose up --build` without `-d` if you want to watch all startup logs live in your terminal.)*

**What happens automatically on the first run (takes ~2–4 minutes):**
1. `fabric-init` generates local Fabric TLS/MSP certificates (`network/crypto-config/`) and the genesis block (`network/channel-artifacts/landchannel.block`).
2. `orderer.land.com`, `peer0.stategov.land.com`, `peer0.operator.land.com`, CouchDBs, MariaDBs, and KeyDB start.
3. `fabric-setup` joins the orderer and both peers to `landchannel`, then packages, installs, approves, and commits the Go `landregistry` smart contract (`AND('StateGovMSP.peer','LandOperatorMSP.peer')`).
4. `payment-service`, `customer-service`, `state-service`, `operator-service`, and `frontend` build and start.

### 4. Verify everything is running
```bash
docker compose ps -a
```
Expected status:
- `fabric-init` and `fabric-setup`: **`Exited (0)`** (one-shot setup containers — this is normal!)
- All other containers (`orderer.land.com`, `peer0.*`, `couchdb.*`, `*-mariadb`, `keydb`, `*-service`, `fabric-cli`, `land-portal-frontend`): **`Up`** (and `(healthy)` for DBs/KeyDB)

### 5. Open the Web Portal
Open **http://localhost:3000** in your browser.

---

## Default Development Accounts

- **State Government Admin Portal:** `stateadmin@gov.land` / `Admin@123`
- **Land Operator Admin Portal:** `operator@landop.com` / `Operator@123`
- **Customer Portal:** Register a new customer account directly from the Customer tab in the UI.

> **Note:** These are hardcoded development credentials for local testing only. Do not use them in production.

---

## Everyday Commands

### Stop containers (keeps your database & blockchain data)
```bash
docker compose down
```

### Start again later (fast startup, reuses existing network & data)
```bash
docker compose up -d
```

### Rebuild after editing backend or frontend code
```bash
docker compose up -d --build
```

### Clean Full Reset (wipes all databases, ledger data, and regenerates Fabric certs)
- **Windows (PowerShell):**
  ```powershell
  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\bootstrap-network.ps1
  ```
- **Linux / macOS (Bash):**
  ```bash
  bash scripts/bootstrap-network.sh
  ```
*(Or manually: `docker compose down --volumes --remove-orphans`, delete `network/crypto-config` and `network/channel-artifacts`, then run `docker compose up -d --build`.)*

---

## Viewing Logs & Health Checks

Follow all container logs:
```bash
docker compose logs -f --tail=100
```

Follow specific services:
```bash
docker compose logs -f --tail=100 fabric-init fabric-setup
docker compose logs -f --tail=100 customer-service state-service operator-service payment-service
docker compose logs -f --tail=100 orderer.land.com peer0.stategov.land.com peer0.operator.land.com
```

Windows formatted flow-log helper:
```powershell
.\logs.cmd
.\logs.cmd -History -Tail 50
.\logs.cmd -Debug
```

Quick API health checks:
```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
curl http://localhost:8084/health
```

---

## Smart Contracts (`chaincode/land-registry`)

The Go chaincode (`landregistry` v1.0 on channel `landchannel`) uses an `AND('StateGovMSP.peer','LandOperatorMSP.peer')` endorsement policy:
- `StateContract`: registers land & mints tokens, lists land for sale, initiates transfers, and approves/rejects transfer requests.
- `OperatorContract`: verifies land records and executes approved token transfers.

To run chaincode unit tests inside `fabric-cli`:
```bash
docker exec fabric-cli bash -c "cd /opt/gopath/src/github.com/hyperledger/fabric/peer/chaincode/land-registry && go test -mod=vendor -v ./..."
```

---

## VS Code Breakpoint Debugging (Optional, Windows)

If you have Go installed on your host machine and want to attach VS Code breakpoints (`F5`) to the Go microservices while Fabric/MariaDB/KeyDB run in Docker:
```powershell
.\debug.cmd on
```
Then open **Run & Debug (`Ctrl+Shift+D`)** in VS Code, select **`Debug ALL Backends (Live Fabric)`**, and press **`F5`**.

When finished debugging, restore full Docker mode:
```powershell
.\debug.cmd off
```

---

## Troubleshooting

- **Docker daemon / `dockerDesktopLinuxEngine` error:** Open **Docker Desktop**, wait for the engine to start, and confirm `docker info` succeeds before running `docker compose up -d --build`.
- **Port already in use (`3000`, `5984`, `6379`, `6984`, `7050-7053`, `8081-8084`, `9051-9052`, `3307-3310`):** Stop the conflicting local service/container or run `docker compose down` for any earlier project stack, then retry.
- **Line-ending (`\r` / `$'\r': command not found`) errors on Windows:** `.gitattributes` enforces LF line endings for `*.sh`. If you cloned before this fix, ensure `scripts/*.sh` use LF (`git checkout -- scripts/*.sh` or `git config core.autocrlf false` and re-checkout).
- **Previously ran an older version and got mismatched certs/channel errors:** Run `.\scripts\bootstrap-network.ps1` (Windows) or `bash scripts/bootstrap-network.sh` (Linux/macOS) to wipe old volumes and regenerate fresh crypto material and channel blocks.
- **Need to inspect `fabric-setup` errors:** Run `docker logs fabric-init` and `docker logs fabric-setup`.
