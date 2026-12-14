import React from 'react';
import { X, Terminal, Layers, Database, ShieldCheck } from 'lucide-react';

interface Props {
  open: boolean;
  onClose: () => void;
}

export const FlowDebuggerModal: React.FC<Props> = ({ open, onClose }) => {
  if (!open) return null;

  return (
    <div className="busy-overlay" style={{ cursor: 'default' }} onClick={onClose}>
      <div
        className="card"
        style={{
          maxWidth: 920,
          width: '100%',
          maxHeight: '88vh',
          overflowY: 'auto',
          margin: 0,
          cursor: 'default',
          border: '1px solid #475569',
        }}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="card-header">
          <div>
            <h3 className="card-title"><Terminal size={18} /> Live Architecture & Hyperledger Fabric Flow Debugger</h3>
            <p className="muted">Complete call path across Frontend, Go Backends, Payment Escrow, Fabric Peers, Raft Orderer, CouchDB, MariaDB, and KeyDB</p>
          </div>
          <button className="btn btn-outline" onClick={onClose}><X size={16} /> Close</button>
        </div>

        <div className="card" style={{ background: '#0f172a', marginBottom: 14 }}>
          <h4 className="card-title" style={{ fontSize: '0.94rem', marginBottom: 8 }}><Terminal size={15} /> Terminal Debugger Commands</h4>
          <p className="muted" style={{ marginBottom: 6 }}>Run inside <span className="mono">C:\Users\Hp\.gemini\antigravity\scratch\land-registry-fabric</span>:</p>
          <p className="mono" style={{ color: '#6ee7b7', marginBottom: 4 }}>.\logs         # Clean step-by-step flow + HLF Proposal/Endorse/Orderer/Commit (IST)</p>
          <p className="mono" style={{ color: '#93c5fd', marginBottom: 4 }}>.\logs -Debug  # Full trace: HTTP + MariaDB + KeyDB + HLF + Chaincode [CC-FLOW] + Peer/Orderer blocks</p>
          <p className="mono" style={{ color: '#fcd34d' }}>.\logs -History -Debug  # Include the last 25 historical lines too</p>
        </div>

        <div className="grid-2" style={{ marginBottom: 14 }}>
          <div className="land-card">
            <h4 className="card-title" style={{ fontSize: '0.92rem' }}><Layers size={15} /> 1. Create Land (StateGovMSP Only)</h4>
            <p className="muted"><strong>StateAdminPortal</strong> → <span className="mono">POST /api/state/lands</span></p>
            <p className="muted">→ <strong>state-service</strong> (<span className="mono">StateService.CreateLand</span>)</p>
            <p className="muted">→ <strong>HLF Gateway</strong> (<span className="mono">StateContract:CreateLand</span>):</p>
            <p className="muted" style={{ paddingLeft: 10 }}>1) Proposal (StateGovMSP) → 2) Both Peers simulate <span className="mono">LandService.CreateLandAndMintTokens</span> (<span className="mono">PutState LAND_...</span> + <span className="mono">TOKEN_...</span>) → 3) Raft Orderer cuts block → 4) Both Peers commit to CouchDB & emit <span className="mono">LandCreated</span></p>
            <p className="muted">→ Saves to <strong>state-mariadb</strong>, syncs <strong>customer-mariadb</strong>, clears <strong>KeyDB</strong>.</p>
          </div>

          <div className="land-card">
            <h4 className="card-title" style={{ fontSize: '0.92rem' }}><ShieldCheck size={15} /> 2. Buy / Sell Land Tokens (3-Step Pipeline)</h4>
            <p className="muted"><strong>Step A (Customer):</strong> <span className="mono">POST /api/customer/transfers/initiate</span> → <strong>payment-service</strong> holds buyer money in escrow → <strong>state-service</strong> submits <span className="mono">StateContract:InitiateTransfer</span> → locks seller tokens + commits Block #N (<span className="mono">INITIATED</span>).</p>
            <p className="muted"><strong>Step B (State Admin):</strong> <span className="mono">POST /api/state/transfers/:id/approve</span> → submits <span className="mono">StateContract:ApproveTransfer</span> → commits Block #N+1 (<span className="mono">STATE_APPROVED</span>) → forwards to <strong>operator-service</strong>.</p>
            <p className="muted"><strong>Step C (Operator Admin):</strong> <span className="mono">POST /api/operator/transfers/:id/execute</span> → submits <span className="mono">OperatorContract:VerifyAndTransferTokens</span> → moves tokens + updates <span className="mono">currentOwners[]</span> & <span className="mono">previousOwners[]</span> → commits Block #N+2 (<span className="mono">COMPLETED</span>) → <strong>payment-service</strong> releases escrow to seller!</p>
          </div>
        </div>

        <div className="card" style={{ background: '#0f172a', marginBottom: 0 }}>
          <h4 className="card-title" style={{ fontSize: '0.92rem', marginBottom: 8 }}><Database size={15} /> Storage & Containers Map</h4>
          <p className="muted"><strong>Blockchain Ledger (Blocks):</strong> <span className="mono">orderer.land.com</span> (Raft) · <span className="mono">peer0.stategov.land.com</span> · <span className="mono">peer0.operator.land.com</span></p>
          <p className="muted"><strong>World State (CouchDB):</strong> <span className="mono">http://localhost:5984/_utils</span> (StateGov) · <span className="mono">http://localhost:6984/_utils</span> (Operator)</p>
          <p className="muted"><strong>Separate MariaDBs:</strong> Customer (<span className="mono">:3307</span>) · State (<span className="mono">:3308</span>) · Operator (<span className="mono">:3309</span>) · Payment (<span className="mono">:3310</span>) | <strong>KeyDB Cache:</strong> <span className="mono">:6379</span></p>
        </div>
      </div>
    </div>
  );
};
