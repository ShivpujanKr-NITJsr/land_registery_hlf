import React, { useEffect, useState } from 'react';
import { Landmark, PlusCircle, CheckCircle2, XCircle, RefreshCw, LogOut, Loader2 } from 'lucide-react';
import { customerApi, stateApi } from '../api/client';
import { BlockingOverlay, ToastContainer, useToast } from '../components/Toast';
import { CustomerUser, Land, TransferItem } from '../types';

export const StateAdminPortal: React.FC = () => {
  const [token, setToken] = useState<string>(() => localStorage.getItem('state_token') || '');
  const [admin, setAdmin] = useState<any>(() => {
    const raw = localStorage.getItem('state_admin');
    return raw ? JSON.parse(raw) : null;
  });
  const [creds, setCreds] = useState({ email: 'stateadmin@gov.land', password: '' });

  const [lands, setLands] = useState<Land[]>([]);
  const [transfers, setTransfers] = useState<TransferItem[]>([]);
  const [customers, setCustomers] = useState<CustomerUser[]>([]);

  const [landForm, setLandForm] = useState({
    parcelNumber: 'P-101',
    surveyNumber: 'SRV-2026-01',
    title: 'Emerald Valley Residential Plot',
    location: 'Plot 14, Tech Park Road',
    district: 'Austin',
    state: 'Texas',
    areaSqFt: 4800,
    valuation: 240000,
    pricePerToken: 2400,
    totalTokens: 100,
    ownerId: '',
    ownerName: '',
  });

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
      const [l, t, c] = await Promise.all([
        stateApi.getLands(jwt),
        stateApi.getTransfers(jwt),
        customerApi.getCustomers(),
      ]);
      setLands(l || []);
      setTransfers(t || []);
      setCustomers(c || []);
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
    await runAction('login', 'Signing in as State Gov Admin...', 'Authenticating StateGovMSP credentials', async () => {
      const res = await stateApi.login(creds);
      localStorage.setItem('state_token', res.token);
      localStorage.setItem('state_admin', JSON.stringify(res.admin));
      setToken(res.token);
      setAdmin(res.admin);
      return { title: 'State Admin Signed In', detail: res.admin.email };
    });
  };

  const handleCreateLand = async (e: React.FormEvent) => {
    e.preventDefault();
    await runAction(
      'create-land',
      'Creating Land & Minting Tokens on Fabric...',
      'Submitting StateContract:CreateLand to both peers via Raft Orderer',
      async () => {
        const created = await stateApi.createLand(token, {
          ...landForm,
          areaSqFt: Number(landForm.areaSqFt),
          valuation: Number(landForm.valuation),
          pricePerToken: Number(landForm.pricePerToken),
          totalTokens: Number(landForm.totalTokens),
        });
        await loadData();
        return {
          title: `Land Created (${created.landId})`,
          detail: `Minted ${created.totalTokens} ${created.tokenSymbol} tokens on both peers`,
        };
      }
    );
  };

  const handleApprove = async (id: string) => {
    await runAction(
      `approve:${id}`,
      `Approving Transfer ${id}...`,
      'Submitting StateContract:ApproveTransfer on Fabric & forwarding to Operator',
      async () => {
        await stateApi.approveTransfer(token, id, 'Approved by State Government Land Registry');
        await loadData();
        return {
          title: `Transfer ${id} Approved`,
          detail: 'Committed on Fabric (STATE_APPROVED) and forwarded to Land Operator',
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
        await stateApi.rejectTransfer(token, id, 'Rejected by State Government review');
        await loadData();
        return {
          title: `Transfer ${id} Rejected`,
          detail: 'Seller tokens unlocked and buyer escrow refunded',
        };
      }
    );
  };

  const logout = () => {
    localStorage.removeItem('state_token');
    localStorage.removeItem('state_admin');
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
            <h2 className="card-title"><Landmark size={20} /> State Government Admin Login</h2>
          </div>
          <p className="muted" style={{ marginBottom: 14 }}>
            Default seeded account: <span className="mono">stateadmin@gov.land</span> / <span className="mono">Admin@123</span>
          </p>
          <form onSubmit={handleLogin}>
            <div className="field">
              <label>State Admin Email</label>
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
                placeholder="Admin@123"
              />
            </div>
            <button className="btn btn-primary" style={{ width: '100%' }} type="submit" disabled={isBusy}>
              {busyAction === 'login' ? <><Loader2 size={16} className="spin" /> Signing In...</> : 'Sign In as State Gov Admin'}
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
            <h2 className="card-title"><Landmark size={20} /> State Government Registry Portal (StateGovMSP)</h2>
            <p className="muted">{admin.username} · Badge {admin.badgeId} · Exclusive Land Creation Authority</p>
          </div>
          <div style={{ display: 'flex', gap: 10 }}>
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
          <h3 className="card-title"><PlusCircle size={18} /> Create Land Asset & Mint Tokens (StateGovMSP Only)</h3>
          <span className="badge badge-emerald">StateContract:CreateLand</span>
        </div>
        <form onSubmit={handleCreateLand}>
          <div className="form-grid">
            <div className="field">
              <label>Parcel Number</label>
              <input required disabled={isBusy} value={landForm.parcelNumber} onChange={(e) => setLandForm({ ...landForm, parcelNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Survey Number</label>
              <input required disabled={isBusy} value={landForm.surveyNumber} onChange={(e) => setLandForm({ ...landForm, surveyNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Land Title</label>
              <input required disabled={isBusy} value={landForm.title} onChange={(e) => setLandForm({ ...landForm, title: e.target.value })} />
            </div>
            <div className="field">
              <label>Location / Address</label>
              <input required disabled={isBusy} value={landForm.location} onChange={(e) => setLandForm({ ...landForm, location: e.target.value })} />
            </div>
            <div className="field">
              <label>District</label>
              <input required disabled={isBusy} value={landForm.district} onChange={(e) => setLandForm({ ...landForm, district: e.target.value })} />
            </div>
            <div className="field">
              <label>State</label>
              <input required disabled={isBusy} value={landForm.state} onChange={(e) => setLandForm({ ...landForm, state: e.target.value })} />
            </div>
            <div className="field">
              <label>Area (sq ft)</label>
              <input type="number" required disabled={isBusy} value={landForm.areaSqFt} onChange={(e) => setLandForm({ ...landForm, areaSqFt: Number(e.target.value) })} />
            </div>
            <div className="field">
              <label>Valuation ($)</label>
              <input type="number" required disabled={isBusy} value={landForm.valuation} onChange={(e) => setLandForm({ ...landForm, valuation: Number(e.target.value) })} />
            </div>
            <div className="field">
              <label>Total Tokens to Mint</label>
              <input type="number" required disabled={isBusy} value={landForm.totalTokens} onChange={(e) => setLandForm({ ...landForm, totalTokens: Number(e.target.value) })} />
            </div>
            <div className="field">
              <label>Price per Token ($)</label>
              <input type="number" required disabled={isBusy} value={landForm.pricePerToken} onChange={(e) => setLandForm({ ...landForm, pricePerToken: Number(e.target.value) })} />
            </div>
            <div className="field">
              <label>Initial Owner Customer</label>
              <select
                disabled={isBusy}
                value={landForm.ownerId}
                onChange={(e) => {
                  const found = customers.find((c) => c.id === e.target.value);
                  setLandForm({
                    ...landForm,
                    ownerId: e.target.value,
                    ownerName: found ? found.fullName : landForm.ownerName,
                  });
                }}
              >
                <option value="">-- Select Registered Customer or Enter Below --</option>
                {customers.map((c) => (
                  <option key={c.id} value={c.id}>{c.fullName} ({c.id})</option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Owner ID (if manual)</label>
              <input required disabled={isBusy} value={landForm.ownerId} onChange={(e) => setLandForm({ ...landForm, ownerId: e.target.value })} placeholder="CUST-..." />
            </div>
            <div className="field">
              <label>Owner Name</label>
              <input required disabled={isBusy} value={landForm.ownerName} onChange={(e) => setLandForm({ ...landForm, ownerName: e.target.value })} placeholder="Alice Johnson" />
            </div>
          </div>
          <button className="btn btn-primary" type="submit" disabled={isBusy}>
            {busyAction === 'create-land' ? (
              <><Loader2 size={16} className="spin" /> Creating & Minting on Fabric...</>
            ) : (
              'Register Land & Mint Tokens on Fabric'
            )}
          </button>
        </form>
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Customer Buy / Sell Requests Pending State Approval</h3>
        </div>
        {transfers.length === 0 ? (
          <p className="muted">No transfer requests received from Customer Backend yet.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Transfer ID</th>
                  <th>Land ID</th>
                  <th>From → To</th>
                  <th>Tokens</th>
                  <th>Price</th>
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
                    <td>${tr.totalPrice}</td>
                    <td><span className="badge badge-amber">{tr.status}</span></td>
                    <td>
                      {tr.status === 'INITIATED' ? (
                        <div style={{ display: 'flex', gap: 8 }}>
                          <button className="btn btn-emerald" disabled={isBusy} onClick={() => handleApprove(tr.transferId)}>
                            {busyAction === `approve:${tr.transferId}` ? <Loader2 size={14} className="spin" /> : <CheckCircle2 size={14} />}
                            {busyAction === `approve:${tr.transferId}` ? 'Approving...' : 'Approve'}
                          </button>
                          <button className="btn btn-rose" disabled={isBusy} onClick={() => handleReject(tr.transferId)}>
                            {busyAction === `reject:${tr.transferId}` ? <Loader2 size={14} className="spin" /> : <XCircle size={14} />}
                            {busyAction === `reject:${tr.transferId}` ? 'Rejecting...' : 'Reject'}
                          </button>
                        </div>
                      ) : (
                        <span className="muted">Processed ({tr.status})</span>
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
          <h3 className="card-title">State MariaDB Registered Lands</h3>
        </div>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Land ID</th>
                <th>Symbol</th>
                <th>Title</th>
                <th>Owner</th>
                <th>Tokens</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              {lands.map((l) => (
                <tr key={l.landId}>
                  <td className="mono">{l.landId}</td>
                  <td className="mono">{l.tokenSymbol}</td>
                  <td>{l.title}</td>
                  <td>{l.ownerName} (<span className="mono">{l.ownerId}</span>)</td>
                  <td>{l.availableTokens} / {l.totalTokens}</td>
                  <td><span className="badge badge-blue">{l.status}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
