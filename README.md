# Hyperledger Fabric Land Registry

A Docker Compose development environment for a land registry and tokenization platform. It includes a React portal, Go microservices, MariaDB databases, KeyDB, and a two-organization Hyperledger Fabric 2.5 network.

## Components

| Component | Service name | Local address |
| --- | --- | --- |
| Web portal | `frontend` | http://localhost:3000 |
| Customer API | `customer-service` | http://localhost:8081 |
| State government API | `state-service` | http://localhost:8082 |
| Land operator API | `operator-service` | http://localhost:8083 |
| Payment API | `payment-service` | http://localhost:8084 |
| Customer MariaDB | `customer-mariadb` | `localhost:3307` |
| State MariaDB | `state-mariadb` | `localhost:3308` |
| Operator MariaDB | `operator-mariadb` | `localhost:3309` |
| Payment MariaDB | `payment-mariadb` | `localhost:3310` |
| KeyDB | `keydb` | `localhost:6379` |
| StateGov CouchDB | `couchdb.stategov` | `localhost:5984` |
| LandOperator CouchDB | `couchdb.operator` | `localhost:6984` |

Fabric runs an orderer and a peer for each organization. The `fabric-cli` container is used by the bootstrap process to join the channel and deploy chaincode.

## Requirements

- Docker Desktop with its Linux engine running (or Docker Engine on Linux).
- Docker Compose v2 (`docker compose`).
- Internet access for the initial image and Go dependency downloads.
- PowerShell on Windows, or Bash on Linux/macOS.

Go and Node.js do not need to be installed on the host; the application builds in Docker.

## First-time setup after cloning

Fabric private credentials are intentionally not stored in Git. The bootstrap script generates those credentials and the channel block locally, starts the infrastructure, joins the orderer and peers to `landchannel`, deploys the `landregistry` chaincode, and builds/starts the application services.

### Windows PowerShell

1. Start Docker Desktop and wait for its Linux engine to be ready.
2. Open PowerShell in the cloned repository's root folder (the folder containing `docker-compose.yml`).
3. Run these commands:

```powershell
Get-Location
docker compose version
docker info
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\bootstrap-network.ps1
docker compose ps
```

### Linux or macOS

From the cloned repository root, with Docker running:

```bash
pwd
docker compose version
docker info
bash scripts/bootstrap-network.sh
docker compose ps
```

Wait for the bootstrap script to finish successfully, then open http://localhost:3000. The first run may take a while while Docker downloads images and dependencies.

Development portal accounts:

- State administrator: `stateadmin@gov.land` / `Admin@123`
- Land operator: `operator@landop.com` / `Operator@123`
- Customers can register through the customer portal.

These are development credentials; do not use them in a production deployment.

> **Important:** The bootstrap scripts delete and regenerate `network/crypto-config` and `network/channel-artifacts`. Do not run bootstrap as the normal way to restart an initialized network. `network/crypto-config` contains private keys and remains excluded from Git. Channel artifacts, including the generated channel block, are not ignored and may be committed if desired.

## Start, stop, and rebuild

After a successful first-time bootstrap, start the existing network and services with:

```powershell
docker compose up -d
docker compose ps
```

The same commands work in Bash. This expects the generated network files and Docker volumes to remain in place.

Stop the containers while keeping their data:

```powershell
docker compose stop
```

Start stopped containers again:

```powershell
docker compose start
```

Or remove containers and the Compose network without deleting persistent volumes:

```powershell
docker compose down
docker compose up -d
```

Rebuild application images after changing service or frontend source:

```powershell
docker compose up -d --build payment-service customer-service state-service operator-service frontend
```

Do not use `docker compose down --volumes` unless you intend to delete the local databases, Fabric ledger data, and cache. To completely reset the development network, run `docker compose down --volumes` and then run the bootstrap script again.

`docker compose up` starts Compose services, but it does not generate Fabric credentials/channel artifacts or deploy chaincode. Use the bootstrap script for a fresh setup. `docker compose run` is for launching a one-off container and requires a service name; it is not the normal command for starting this stack.

## View logs

Follow logs from all Compose services, showing the most recent 100 lines per service:

```powershell
docker compose logs --follow --tail=100
```

Follow only selected services:

```powershell
docker compose logs --follow --tail=100 customer-service payment-service
docker compose logs --follow --tail=100 peer0.stategov.land.com peer0.operator.land.com
```

Add timestamps if useful:

```powershell
docker compose logs --follow --timestamps --tail=100
```

Press `Ctrl+C` to stop following logs; this does not stop the containers. To see which containers are running, use `docker compose ps`.

On Windows, this checkout also has a formatted flow-log helper:

```powershell
.\logs.cmd
.\logs.cmd -History -Tail 50
.\logs.cmd -VerboseFlow -IncludePeers
```

## Smart contracts

The `chaincode/land-registry` Go chaincode is deployed as `landregistry` on channel `landchannel`, with an endorsement policy requiring both `StateGovMSP` and `LandOperatorMSP`.

- `StateContract` registers land and mints shares, initiates transfers, and approves or rejects transfer requests.
- `OperatorContract` verifies land records and completes approved token transfers.

The bootstrap process vendors the chaincode Go dependencies before packaging and deploying it.

## Keeping the repository small and safe

The root `.gitignore` excludes frontend dependencies/build output, local environment files, generated Fabric private credentials, and local logs. It does not ignore channel artifacts, generated chaincode vendor dependencies, Go test output, or OS/editor files; review these before staging if you do not want them in the repository. Keep source code, Dockerfiles, Go module files, frontend lockfiles, migrations, bootstrap scripts, `docker-compose.yml`, and Fabric YAML configuration files under version control so a fresh clone can be built.

Before pushing, inspect what Git will include:

```powershell
git status --short --ignored
git ls-files -- .env .env.* network/crypto-config/ network/channel-artifacts/
git diff --cached --name-only
git diff --cached
```

Ignored untracked files are not included by a normal `git add`; never force-add generated keys, certificates, `.env` files, or local data. Ignore rules do not remove files already tracked or staged, so inspect the staged diff before committing. Channel artifacts and vendored Go dependencies are not ignored, so a normal `git add -A` can include them.

In this checkout, `frontend/dist` contains previously tracked build files. To stop including that generated directory in future commits while keeping it on your computer, run this once:

```powershell
git rm -r --cached frontend/dist
```

Then stage your intended changes and verify them before committing:

```powershell
git add -A
git status --short
git diff --cached --name-only
git diff --cached
```

Check the staged diff for private information before pushing. Do not use `git add -f` on ignored files. Do not add generated Fabric private keys or `.env` secrets to Git.

## Troubleshooting

- **Cannot connect to `dockerDesktopLinuxEngine`:** Start Docker Desktop, make sure the Linux engine is selected and ready, then verify with `docker info`.
- **Image build cannot fetch Alpine packages:** Check internet access, VPN/proxy settings, or Docker DNS, then retry the build.
- **Port already in use:** Stop the other process/container using the port listed in the component table, then retry.
- **Application starts but Fabric calls fail:** Confirm bootstrap completed successfully and both peers, the orderer, and `fabric-cli` are running with `docker compose ps`.
