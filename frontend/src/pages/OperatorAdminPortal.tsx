import React, { useEffect, useState } from 'react';
import { ShieldCheck, CheckCheck, XCircle, RefreshCw, LogOut, AlertTriangle, Activity, Loader2 } from 'lucide-react';
import { operatorApi } from '../api/client';
import { BlockingOverlay, ToastContainer, useToast } from '../components/Toast';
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
  const busyRef = React.useRef(false);
  const [busyAction, setBusyAction] = useState<string | null>(null);
  const [busyLabel, setBusyLabel] = useState<string>('');
  const [busyDetail, setBusyDetail] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const toast = useToast();
  const isBusy = busyAction !== null;

  const runAction = async (
    actionKey: string,
    pendingTitle: string,
    pendingDetail: string,
    fn: () => Promise<{ title: string; detail: string }>
  ) => {
    if (busyRef.current) return;
    busyRef.current = true;
    setBusyAction(actionKey);
    setBusyLabel(pendingTitle);
    setBusyDetail(pendingDetail);
    const pendingId = toast.push('info', pendingTitle, pendingDetail, 0);
    try {
      const res = await fn();
      toast.replace(pendingId, 'success', res.title, res.detail, 5500);
    } catch (e: any) {
      toast.replace(pendingId, 'error', 'Action Failed', e.message, 7000);
    } finally {
      busyRef.current = false;
      setBusyAction(null);
      setBusyLabel('');
      setBusyDetail('');
    }
  };

  const loadData = async (jwt = token) => {
    if (!jwt) return;
    setLoading(true);
    try {
      const [tr, ev] = await Promise.all([operatorApi.getTransfers(jwt), operatorApi.getEvents(jwt)]);
      setTransfers(tr || []);
      setEvents(ev || []);
    } catch (e: any) {
      toast.push('error', 'Refresh Failed', e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (token) loadData(token);
  }, [token]);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    await runAction('login', 'Signing in as Land Operator Admin...', 'Authenticating LandOperatorMSP credentials', async () => {
      const res = await operatorApi.login(creds);
      localStorage.setItem('op_token', res.token);
      localStorage.setItem('op_admin', JSON.stringify(res.admin));
      setToken(res.token);
      setAdmin(res.admin);
      return { title: 'Operator Admin Signed In', detail: res.admin.email };
    });
  };

  const handleExecute = async (id: string) => {
    await runAction(
      `execute:${id}`,
      `Executing Token & Payment Settlement (${id})...`,
      'Submitting OperatorContract:VerifyAndTransferTokens to both peers & releasing escrow',
      async () => {
        const tr = await operatorApi.executeTransfer(token, id, 'Final operator verification & stamp duty cleared');
        await loadData();
        return {
          title: `Transfer ${id} Committed!`,
          detail: `Tokens moved on both peers & funds released to seller (Tx: ${tr.txId ? tr.txId.slice(0, 14) + '...' : 'committed'})`,
        };
      }
    );
  };

  const handleReject = async (id: string) => {
    await runAction(
      `reject:${id}`,
      `Rejecting Transfer ${id}...`,
      'Unlocking seller tokens on Fabric & refunding buyer escrow',
      async () => {
        await operatorApi.rejectTransfer(token, id, 'Operator verification failed');
        await loadData();
        return { title: `Transfer ${id} Rejected`, detail: 'Tokens unlocked and buyer escrow refunded' };
      }
    );
  };

  const handleTestCreateGuard = async () => {
    if (busyRef.current) return;
    busyRef.current = true;
    setBusyAction('guard');
    setBusyLabel('Testing State-Only Create Guard on Fabric...');
    setBusyDetail('Invoking OperatorContract:CreateLand as LandOperatorMSP');
    const pendingId = toast.push('info', 'Testing MSP Guard...', 'Invoking OperatorContract:CreateLand as LandOperatorMSP', 0);
    try {
      await operatorApi.attemptCreateLand(token);
      toast.replace(pendingId, 'error', 'Unexpected Success', 'LandOperatorMSP should not be able to create land!', 6000);
    } catch (e: any) {
      toast.replace(pendingId, 'success', 'Chaincode MSP Guard Verified', `Rejected LandOperatorMSP as expected: ${e.message}`, 6500);
    } finally {
      busyRef.current = false;
      setBusyAction(null);
      setBusyLabel('');
      setBusyDetail('');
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
      <>
        <BlockingOverlay visible={isBusy} title={busyLabel} detail={busyDetail} />
        <ToastContainer toasts={toast.toasts} onDismiss={toast.dismiss} />
        <div className="card auth-box">
          <div className="card-header">
            <h2 className="card-title"><ShieldCheck size={20} /> Land Operator Admin Login</h2>
          </div>
          <p className="muted" style={{ marginBottom: 14 }}>
            Default seeded account: <span className="mono">operator@landop.com</span> / <span className="mono">Operator@123</span>
          </p>
          <form onSubmit={handleLogin}>
            <div className="field">
              <label>Operator Admin Email</label>
              <input
                type="email"
                required
                disabled={isBusy}
                value={creds.email}
                onChange={(e) => setCreds({ ...creds, email: e.target.value })}
              />
            </div>
            <div className="field">
              <label>Password</label>
              <input
                type="password"
                required
                disabled={isBusy}
                value={creds.password}
                onChange={(e) => setCreds({ ...creds, password: e.target.value })}
                placeholder="Operator@123"
              />
            </div>
            <button className="btn btn-primary" style={{ width: '100%' }} type="submit" disabled={isBusy}>
              {busyAction === 'login' ? <><Loader2 size={16} className="spin" /> Signing In...</> : 'Sign In as Land Operator Admin'}
            </button>
          </form>
        </div>
      </>
    );
  }

  return (
    <div>
      <BlockingOverlay visible={isBusy} title={busyLabel} detail={busyDetail} />
      <ToastContainer toasts={toast.toasts} onDismiss={toast.dismiss} />

      {isBusy && (
        <div className="processing-banner">
          <Loader2 size={18} className="spin" />
          <span>{busyLabel} Please wait — actions are paused until Fabric commits.</span>
        </div>
      )}

      <div className="card">
        <div className="card-header">
          <div>
            <h2 className="card-title"><ShieldCheck size={20} /> Land Operator Portal (LandOperatorMSP)</h2>
            <p className="muted">{admin.username} · License {admin.licenseNo} · Executes Final Token Transfer on Fabric</p>
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-outline" disabled={isBusy} onClick={handleTestCreateGuard}>
              {busyAction === 'guard' ? <Loader2 size={15} className="spin" /> : <AlertTriangle size={15} />}
              {busyAction === 'guard' ? 'Testing Guard...' : 'Test State-Only Create Guard'}
            </button>
            <button className="btn btn-outline" disabled={loading || isBusy} onClick={() => loadData()}>
              <RefreshCw size={15} className={loading ? 'spin' : ''} /> Refresh
            </button>
            <button className="btn btn-rose" disabled={isBusy} onClick={logout}>
              <LogOut size={15} /> Logout
            </button>
          </div>
        </div>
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
                          <button className="btn btn-emerald" disabled={isBusy} onClick={() => handleExecute(tr.transferId)}>
                            {busyAction === `execute:${tr.transferId}` ? <Loader2 size={14} className="spin" /> : <CheckCheck size={14} />}
                            {busyAction === `execute:${tr.transferId}` ? 'Committing...' : 'Verify & Transfer Tokens'}
                          </button>
                          <button className="btn btn-rose" disabled={isBusy} onClick={() => handleReject(tr.transferId)}>
                            {busyAction === `reject:${tr.transferId}` ? <Loader2 size={14} className="spin" /> : <XCircle size={14} />}
                            {busyAction === `reject:${tr.transferId}` ? 'Rejecting...' : 'Reject'}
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
