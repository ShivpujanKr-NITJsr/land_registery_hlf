# Hyperledger Fabric Land Registry & Tokenization Platform

A complete blockchain-backed Land Buy/Sell & Tokenization platform built on **Hyperledger Fabric 2.5** (Raft Orderer, 2 Orgs with 1 Peer each + CouchDB), **3 Go Microservices** with **3 separate MariaDB instances**, **KeyDB** cache store, **Go Fabric Event Listeners**, and a **React + TypeScript** multi-portal frontend.

## Architecture

```
Customer Portal (React)
      │
      ▼
Customer Go Backend (:8081) ◄──► Customer MariaDB (:3307) + KeyDB (:6379)
      │
      ▼
State Government Go Backend (:8082) ◄──► State MariaDB (:3308)
      │
      ▼
Operator Go Backend (:8083) ◄──► Operator MariaDB (:3309)
      │
      ▼
Fabric Gateway (Go SDK)
      │
      ├───────────────────────┐
      ▼                       ▼
peer0.stategov.land.com   peer0.operator.land.com
  (StateGovMSP + CouchDB)   (LandOperatorMSP + CouchDB)
      │                       │
      └───────────┬───────────┘
                  ▼
        orderer.land.com (Raft)
                  │
                  ▼
      Block Creation & Commit (Both Peers)
                  │
                  ▼
        Fabric Chaincode Events
                  │
                  ▼
     Go Event Listeners (All 3 Services)
                  │
                  ▼
      MariaDB + KeyDB Cache Updates
```

## Smart Contracts (`chaincode/land-registry`)

Two smart contracts deployed together in chaincode `landregistry` on channel `landchannel` with endorsement policy `AND('StateGovMSP.peer','LandOperatorMSP.peer')`:

1. **`StateContract`** (`contracts/state_contract.go`)
   - `CreateLand`: **Restricted strictly to `StateGovMSP`**. Registers land parcel in CouchDB (`docType: "land"`) and mints tokenized shares (`docType: "landToken"`).
   - `InitiateTransfer`: Locks seller tokens (`Balance -> LockedBalance`) and creates a transfer request (`INITIATED`).
   - `ApproveTransfer`: Restricted to `StateGovMSP`. Transitions transfer to `STATE_APPROVED`.
   - `RejectTransfer`: Unlocks seller tokens and marks transfer `REJECTED`.
2. **`OperatorContract`** (`contracts/operator_contract.go`)
   - `CreateLand`: Exposes the land creation interface, enforcing `StateGovMSP` authorization so calls from `LandOperatorMSP` are rejected.
   - `VerifyLandRecord`: Records operator verification (`LandOperatorMSP`).
   - `VerifyAndTransferTokens`: Restricted to `LandOperatorMSP`. Deducts seller's locked tokens, credits buyer's `LandToken` balance, updates land ownership metadata, commits to both peers, and emits `TokenTransferred`.

## Separate Databases & Cache

- **Customer MariaDB**: `customer-mariadb` (`localhost:3307`, DB `customer_db`)
- **State MariaDB**: `state-mariadb` (`localhost:3308`, DB `state_db`)
- **Operator MariaDB**: `operator-mariadb` (`localhost:3309`, DB `operator_db`)
- **KeyDB Cache**: `keydb` (`localhost:6379`)
- **Peer State DBs**: CouchDB `couchdb.stategov` (`localhost:5984`) and `couchdb.operator` (`localhost:6984`)

## Quick Start (Docker Desktop Running)

Before bootstrapping, start Docker Desktop and wait for its Linux engine to be ready. The PowerShell script checks the daemon before removing or regenerating network artifacts.

1. **PowerShell (Windows):**
   ```powershell
   ./scripts/bootstrap-network.ps1
   ```
   Or **Bash (Linux/WSL/Git Bash):**
   ```bash
   chmod +x scripts/*.sh
   ./scripts/bootstrap-network.sh
   ```

2. Open **http://localhost:3000** in your browser:
   - **Customer Portal**: Register a new customer account (or two accounts to buy/sell between people).
   - **State Govt Admin**: Login with `stateadmin@gov.land` / `Admin@123` to create land parcels & mint tokens, and approve customer buy/sell requests.
   - **Land Operator Admin**: Login with `operator@landop.com` / `Operator@123` to verify & execute final token transfers on both Fabric peers.
