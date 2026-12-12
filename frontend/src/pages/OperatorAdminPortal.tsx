import React, { useEffect, useState } from 'react';
import { ShieldCheck, CheckCheck, XCircle, RefreshCw, LogOut, AlertTriangle, Activity } from 'lucide-react';
import { operatorApi } from '../api/client';
import { LedgerEvent, TransferItem } from '../types';

export const OperatorAdminPortal: React.FC = () => {
  const [token, setToken] = useState<string>(() => localStorage.getItem('op_token') || '');
  const [admin, setAdmin] = useState<any>(() => {
    const raw = localStorage.getItem('op_admin');
    return raw ? JSON.parse(raw) : null;
  });
  const [creds, setCreds] = useState({ email: 'operator@landop.com', password: '' });

  const [transfers, setTransfers] = useState<TransferItem[]>([]);
  const [events, setEvents] = useState<LedgerEvent[]>([]);
  const [msg, setMsg] = useState('');
  const [err, setErr] = useState('');

  const loadData = async (jwt = token) => {
    if (!jwt) return;
    setErr('');
    try {
      const [tr, ev] = await Promise.all([operatorApi.getTransfers(jwt), operatorApi.getEvents(jwt)]);
      setTransfers(tr || []);
      setEvents(ev || []);
    } catch (e: any) {
      setErr(e.message);
    }
  };

  useEffect(() => {
    if (token) loadData(token);
  }, [token]);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    try {
      const res = await operatorApi.login(creds);
      localStorage.setItem('op_token', res.token);
      localStorage.setItem('op_admin', JSON.stringify(res.admin));
      setToken(res.token);
      setAdmin(res.admin);
    } catch (e: any) {
      setErr(e.message);
    }
  };

  const handleExecute = async (id: string) => {
    setErr('');
    setMsg('');
    try {
      const tr = await operatorApi.executeTransfer(token, id, 'Final operator verification & stamp duty cleared');
      setMsg(`Transfer ${id} committed to both StateGov & LandOperator peers! TxID: ${tr.txId || 'committed'}`);
      loadData();
    } catch (e: any) {
      setErr(e.message);
    }
  };

  const handleReject = async (id: string) => {
    setErr('');
    setMsg('');
    try {
      await operatorApi.rejectTransfer(token, id, 'Operator verification failed');
      setMsg(`Transfer ${id} rejected.`);
      loadData();
    } catch (e: any) {
      setErr(e.message);
    }
  };

  const handleTestCreateGuard = async () => {
    setErr('');
    setMsg('');
    try {
      await operatorApi.attemptCreateLand(token);
    } catch (e: any) {
      setMsg(`Chaincode Guard Verified — OperatorContract:CreateLand rejected LandOperatorMSP as expected: "${e.message}"`);
    }
  };

  const logout = () => {
    localStorage.removeItem('op_token');
    localStorage.removeItem('op_admin');
    setToken('');
    setAdmin(null);
  };

  if (!token || !admin) {
    return (
      <div className="card auth-box">
        <div className="card-header">
          <h2 className="card-title"><ShieldCheck size={20} /> Land Operator Admin Login</h2>
        </div>
        <p className="muted" style={{ marginBottom: 14 }}>
          Default seeded account: <span className="mono">operator@landop.com</span> / <span className="mono">Operator@123</span>
        </p>
        {err && <div className="alert alert-error">{err}</div>}
        <form onSubmit={handleLogin}>
          <div className="field">
            <label>Operator Admin Email</label>
            <input
              type="email"
              required
              value={creds.email}
              onChange={(e) => setCreds({ ...creds, email: e.target.value })}
            />
          </div>
          <div className="field">
            <label>Password</label>
            <input
              type="password"
              required
              value={creds.password}
              onChange={(e) => setCreds({ ...creds, password: e.target.value })}
              placeholder="Operator@123"
            />
          </div>
          <button className="btn btn-primary" style={{ width: '100%' }} type="submit">
            Sign In as Land Operator Admin
          </button>
        </form>
      </div>
    );
  }

  return (
    <div>
      <div className="card">
        <div className="card-header">
          <div>
            <h2 className="card-title"><ShieldCheck size={20} /> Land Operator Portal (LandOperatorMSP)</h2>
            <p className="muted">{admin.username} · License {admin.licenseNo} · Executes Final Token Transfer on Fabric</p>
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-outline" onClick={handleTestCreateGuard}>
              <AlertTriangle size={15} /> Test State-Only Create Guard
            </button>
            <button className="btn btn-outline" onClick={() => loadData()}>
              <RefreshCw size={15} /> Refresh
            </button>
            <button className="btn btn-rose" onClick={logout}>
              <LogOut size={15} /> Logout
            </button>
          </div>
        </div>
        {err && <div className="alert alert-error">{err}</div>}
        {msg && <div className="alert alert-success">{msg}</div>}
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">State-Approved Transfers Queue (OperatorContract:VerifyAndTransferTokens)</h3>
        </div>
        {transfers.length === 0 ? (
          <p className="muted">No state-approved transfers in Operator queue yet.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Transfer ID</th>
                  <th>Land ID</th>
                  <th>From → To</th>
                  <th>Tokens</th>
                  <th>State Approved By</th>
                  <th>Status</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                {transfers.map((tr) => (
                  <tr key={tr.transferId}>
                    <td className="mono">{tr.transferId}</td>
                    <td className="mono">{tr.landId}</td>
                    <td className="mono">{tr.fromOwnerId} → {tr.toOwnerId}</td>
                    <td>{tr.tokenAmount}</td>
                    <td className="mono">{tr.stateApprovedBy || '—'}</td>
                    <td>
                      <span className={`badge ${tr.status === 'COMPLETED' ? 'badge-emerald' : 'badge-violet'}`}>
                        {tr.status}
                      </span>
                    </td>
                    <td>
                      {tr.status === 'STATE_APPROVED' ? (
                        <div style={{ display: 'flex', gap: 8 }}>
                          <button className="btn btn-emerald" onClick={() => handleExecute(tr.transferId)}>
                            <CheckCheck size={14} /> Verify & Transfer Tokens
                          </button>
                          <button className="btn btn-rose" onClick={() => handleReject(tr.transferId)}>
                            <XCircle size={14} /> Reject
                          </button>
                        </div>
                      ) : (
                        <span className="muted mono">{tr.txId ? `Tx: ${tr.txId.slice(0, 12)}...` : tr.status}</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><Activity size={18} /> Committed Fabric Chaincode Events (Go Event Listener)</h3>
        </div>
        {events.length === 0 ? (
          <p className="muted">Waiting for Hyperledger Fabric block commit events...</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Block</th>
                  <th>Event Name</th>
                  <th>Transaction ID</th>
                  <th>Processed At</th>
                </tr>
              </thead>
              <tbody>
                {events.map((ev) => (
                  <tr key={ev.id}>
                    <td><span className="badge badge-blue">#{ev.blockNumber}</span></td>
                    <td><strong>{ev.eventName}</strong></td>
                    <td className="mono">{ev.txId}</td>
                    <td className="muted">{new Date(ev.processedAt).toLocaleString()}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
};
