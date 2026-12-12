import React, { useEffect, useState } from 'react';
import { Coins, ArrowRightLeft, RefreshCw, LogOut, ShoppingCart, Send } from 'lucide-react';
import { customerApi } from '../api/client';
import { CustomerUser, Land, LandToken, TransferItem } from '../types';

export const CustomerPortal: React.FC = () => {
  const [token, setToken] = useState<string>(() => localStorage.getItem('cust_token') || '');
  const [user, setUser] = useState<CustomerUser | null>(() => {
    const raw = localStorage.getItem('cust_user');
    return raw ? JSON.parse(raw) : null;
  });
  const [authMode, setAuthMode] = useState<'login' | 'register'>('login');
  const [form, setForm] = useState({ fullName: '', email: '', password: '', phone: '' });

  const [lands, setLands] = useState<Land[]>([]);
  const [landsSource, setLandsSource] = useState<string>('');
  const [myTokens, setMyTokens] = useState<LandToken[]>([]);
  const [transfers, setTransfers] = useState<TransferItem[]>([]);
  const [customers, setCustomers] = useState<CustomerUser[]>([]);
  const [buyAmounts, setBuyAmounts] = useState<Record<string, number>>({});
  const [sellForm, setSellForm] = useState({ landId: '', toOwnerId: '', tokenAmount: 10 });

  const [msg, setMsg] = useState<string>('');
  const [err, setErr] = useState<string>('');
  const [loading, setLoading] = useState(false);

  const loadData = async (jwt = token) => {
    if (!jwt) return;
    setLoading(true);
    setErr('');
    try {
      const [landRes, tokRes, trRes, custRes] = await Promise.all([
        customerApi.getLands(),
        customerApi.getMyTokens(jwt),
        customerApi.getMyTransfers(jwt),
        customerApi.getCustomers(),
      ]);
      setLands(landRes.lands || []);
      setLandsSource(landRes.source);
      setMyTokens(tokRes.tokens || []);
      setTransfers(trRes || []);
      setCustomers(custRes || []);
    } catch (e: any) {
      setErr(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (token) loadData(token);
  }, [token]);

  const handleAuth = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    setMsg('');
    try {
      const res =
        authMode === 'register'
          ? await customerApi.register(form)
          : await customerApi.login({ email: form.email, password: form.password });
      localStorage.setItem('cust_token', res.token);
      localStorage.setItem('cust_user', JSON.stringify(res.customer));
      setToken(res.token);
      setUser(res.customer);
    } catch (e: any) {
      setErr(e.message);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('cust_token');
    localStorage.removeItem('cust_user');
    setToken('');
    setUser(null);
  };

  const handleBuy = async (land: Land) => {
    setErr('');
    setMsg('');
    const qty = buyAmounts[land.landId] || 10;
    try {
      const tr = await customerApi.initiateTransfer(token, {
        landId: land.landId,
        fromOwnerId: land.ownerId,
        tokenAmount: qty,
        requestType: 'BUY',
      });
      setMsg(`BUY transfer ${tr.transferId} initiated! Sent to State Government Go Backend for approval.`);
      loadData();
    } catch (e: any) {
      setErr(e.message);
    }
  };

  const handleSell = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr('');
    setMsg('');
    try {
      const tr = await customerApi.initiateTransfer(token, {
        landId: sellForm.landId,
        toOwnerId: sellForm.toOwnerId,
        tokenAmount: Number(sellForm.tokenAmount),
        requestType: 'SELL',
      });
      setMsg(`SELL transfer ${tr.transferId} initiated! Sent to State Government Go Backend.`);
      loadData();
    } catch (e: any) {
      setErr(e.message);
    }
  };

  if (!token || !user) {
    return (
      <div className="card auth-box">
        <div className="card-header">
          <h2 className="card-title">Customer Portal {authMode === 'login' ? 'Sign In' : 'Register'}</h2>
          <button
            className="btn btn-outline"
            onClick={() => setAuthMode(authMode === 'login' ? 'register' : 'login')}
          >
            {authMode === 'login' ? 'Need an account?' : 'Have an account?'}
          </button>
        </div>
        {err && <div className="alert alert-error">{err}</div>}
        <form onSubmit={handleAuth}>
          {authMode === 'register' && (
            <>
              <div className="field">
                <label>Full Name</label>
                <input
                  required
                  value={form.fullName}
                  onChange={(e) => setForm({ ...form, fullName: e.target.value })}
                  placeholder="Alice Johnson"
                />
              </div>
              <div className="field">
                <label>Phone</label>
                <input
                  value={form.phone}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                  placeholder="+1-555-0101"
                />
              </div>
            </>
          )}
          <div className="field">
            <label>Email</label>
            <input
              type="email"
              required
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              placeholder="alice@example.com"
            />
          </div>
          <div className="field">
            <label>Password</label>
            <input
              type="password"
              required
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              placeholder="Min 6 characters"
            />
          </div>
          <button className="btn btn-primary" style={{ width: '100%' }} type="submit">
            {authMode === 'login' ? 'Sign In to Customer Portal' : 'Register Customer Account'}
          </button>
        </form>
      </div>
    );
  }

  return (
    <div>
      <div className="pipeline">
        <span>Flow:</span>
        <span className="badge badge-blue">Customer Portal</span> →
        <span className="badge badge-blue">Customer Go + MariaDB + KeyDB</span> →
        <span className="badge badge-amber">State Gov Peer Review</span> →
        <span className="badge badge-violet">Land Operator Token Commit</span> →
        <span className="badge badge-emerald">Both Peers Committed</span>
      </div>

      <div className="card">
        <div className="card-header">
          <div>
            <h2 className="card-title">Welcome, {user.fullName}</h2>
            <p className="muted mono">Customer ID: {user.id} · {user.email}</p>
          </div>
          <div style={{ display: 'flex', gap: 10 }}>
            <button className="btn btn-outline" onClick={() => loadData()} disabled={loading}>
              <RefreshCw size={15} /> Refresh
            </button>
            <button className="btn btn-rose" onClick={handleLogout}>
              <LogOut size={15} /> Logout
            </button>
          </div>
        </div>
        {err && <div className="alert alert-error">{err}</div>}
        {msg && <div className="alert alert-success">{msg}</div>}
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><ShoppingCart size={18} /> Tokenized Land Marketplace</h3>
          {landsSource && <span className="badge badge-violet">Cache/Ledger Source: {landsSource.toUpperCase()}</span>}
        </div>
        {lands.length === 0 ? (
          <p className="muted">No lands registered yet. Log into State Government Admin Portal to create & mint land tokens.</p>
        ) : (
          <div className="grid-3">
            {lands.map((land) => (
              <div className="land-card" key={land.landId}>
                <div>
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8 }}>
                    <span className="badge badge-blue">{land.tokenSymbol}</span>
                    <span className="badge badge-emerald">{land.status}</span>
                  </div>
                  <h4 style={{ marginBottom: 4 }}>{land.title}</h4>
                  <p className="muted">{land.location}, {land.district}, {land.state}</p>
                  <p className="muted" style={{ marginTop: 6 }}>
                    Parcel: <span className="mono">{land.parcelNumber}</span> · Area: {land.areaSqFt} sq ft
                  </p>
                  <p className="muted">
                    Owner: <strong>{land.ownerName}</strong> (<span className="mono">{land.ownerId}</span>)
                  </p>
                  <p style={{ marginTop: 8, fontWeight: 700 }}>
                    ${land.pricePerToken} / token · {land.availableTokens} / {land.totalTokens} available
                  </p>
                </div>
                {land.ownerId !== user.id ? (
                  <div style={{ display: 'flex', gap: 8 }}>
                    <input
                      type="number"
                      min={1}
                      max={land.availableTokens || land.totalTokens}
                      value={buyAmounts[land.landId] ?? 10}
                      onChange={(e) => setBuyAmounts({ ...buyAmounts, [land.landId]: Number(e.target.value) })}
                      style={{ width: 84, padding: '8px', borderRadius: 8, background: '#0b1120', border: '1px solid #334155', color: '#fff' }}
                    />
                    <button className="btn btn-primary" style={{ flex: 1 }} onClick={() => handleBuy(land)}>
                      Buy Tokens
                    </button>
                  </div>
                ) : (
                  <span className="badge badge-amber">You are the primary owner</span>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="grid-2">
        <div className="card">
          <div className="card-header">
            <h3 className="card-title"><Coins size={18} /> My Land Token Portfolio</h3>
          </div>
          {myTokens.length === 0 ? (
            <p className="muted">You do not hold any land tokens yet.</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Token</th>
                    <th>Land ID</th>
                    <th>Active</th>
                    <th>Locked</th>
                    <th>Status</th>
                  </tr>
                </thead>
                <tbody>
                  {myTokens.map((t) => (
                    <tr key={t.tokenId}>
                      <td className="mono">{t.tokenSymbol}</td>
                      <td className="mono">{t.landId}</td>
                      <td><strong>{t.balance}</strong></td>
                      <td>{t.lockedBalance}</td>
                      <td><span className="badge badge-emerald">{t.status}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <div className="card">
          <div className="card-header">
            <h3 className="card-title"><Send size={18} /> Sell / Transfer Owned Tokens</h3>
          </div>
          <form onSubmit={handleSell}>
            <div className="field">
              <label>Select Owned Land</label>
              <select
                required
                value={sellForm.landId}
                onChange={(e) => setSellForm({ ...sellForm, landId: e.target.value })}
              >
                <option value="">-- Choose land from your tokens --</option>
                {myTokens.filter((t) => t.balance > 0).map((t) => (
                  <option key={t.tokenId} value={t.landId}>
                    {t.tokenSymbol} ({t.landId}) — {t.balance} tokens available
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Recipient Customer</label>
              <select
                required
                value={sellForm.toOwnerId}
                onChange={(e) => setSellForm({ ...sellForm, toOwnerId: e.target.value })}
              >
                <option value="">-- Choose buyer customer --</option>
                {customers.filter((c) => c.id !== user.id).map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.fullName} ({c.id})
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Token Amount</label>
              <input
                type="number"
                min={1}
                required
                value={sellForm.tokenAmount}
                onChange={(e) => setSellForm({ ...sellForm, tokenAmount: Number(e.target.value) })}
              />
            </div>
            <button className="btn btn-emerald" type="submit">
              Initiate Sell Transfer
            </button>
          </form>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><ArrowRightLeft size={18} /> My Transfer Requests & Blockchain Status</h3>
        </div>
        {transfers.length === 0 ? (
          <p className="muted">No transfers initiated yet.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Transfer ID</th>
                  <th>Type</th>
                  <th>Land</th>
                  <th>From → To</th>
                  <th>Tokens</th>
                  <th>Total Price</th>
                  <th>Status</th>
                  <th>Tx ID</th>
                </tr>
              </thead>
              <tbody>
                {transfers.map((tr) => (
                  <tr key={tr.transferId}>
                    <td className="mono">{tr.transferId}</td>
                    <td><span className="badge badge-blue">{tr.requestType}</span></td>
                    <td className="mono">{tr.landId}</td>
                    <td className="mono">{tr.fromOwnerId} → {tr.toOwnerId}</td>
                    <td>{tr.tokenAmount}</td>
                    <td>${tr.totalPrice}</td>
                    <td>
                      <span
                        className={`badge ${
                          tr.status === 'COMPLETED'
                            ? 'badge-emerald'
                            : tr.status === 'REJECTED'
                            ? 'badge-rose'
                            : tr.status === 'STATE_APPROVED'
                            ? 'badge-violet'
                            : 'badge-amber'
                        }`}
                      >
                        {tr.status}
                      </span>
                    </td>
                    <td className="mono">{tr.txId ? tr.txId.slice(0, 14) + '...' : '—'}</td>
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
