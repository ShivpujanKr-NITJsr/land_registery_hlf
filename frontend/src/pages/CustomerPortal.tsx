import React, { useEffect, useState } from 'react';
import {
  Coins, ArrowRightLeft, RefreshCw, LogOut, ShoppingCart, Send,
  Wallet as WalletIcon, ArrowDownToLine, ArrowUpFromLine, Loader2, Eye
} from 'lucide-react';
import { customerApi } from '../api/client';
import { BlockingOverlay, ToastContainer, useToast } from '../components/Toast';
import { LandDetailsModal } from '../components/LandDetailsModal';
import { CustomerUser, Land, LandToken, PaymentTx, TransferItem, Wallet } from '../types';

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
  const [selectedLand, setSelectedLand] = useState<Land | null>(null);
  const [myTokens, setMyTokens] = useState<LandToken[]>([]);
  const [transfers, setTransfers] = useState<TransferItem[]>([]);
  const [customers, setCustomers] = useState<CustomerUser[]>([]);
  const [wallet, setWallet] = useState<Wallet | null>(null);
  const [walletTxs, setWalletTxs] = useState<PaymentTx[]>([]);
  const [depositAmt, setDepositAmt] = useState<number>(50000);
  const [withdrawAmt, setWithdrawAmt] = useState<number>(10000);
  const [buyAmounts, setBuyAmounts] = useState<Record<string, number>>({});
  const [buyFromOwner, setBuyFromOwner] = useState<Record<string, string>>({});
  const [sellForm, setSellForm] = useState({ landId: '', toOwnerId: '', tokenAmount: 10 });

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
      const [landRes, tokRes, trRes, custRes, walRes, wtxRes] = await Promise.all([
        customerApi.getLands(),
        customerApi.getMyTokens(jwt),
        customerApi.getMyTransfers(jwt),
        customerApi.getCustomers(),
        customerApi.getWallet(jwt),
        customerApi.getWalletTransactions(jwt),
      ]);
      setLands(landRes.lands || []);
      setLandsSource(landRes.source);
      setMyTokens(tokRes.tokens || []);
      setTransfers(trRes || []);
      setCustomers(custRes || []);
      setWallet(walRes || null);
      setWalletTxs(wtxRes || []);
    } catch (e: any) {
      toast.push('error', 'Failed to refresh data', e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (token) loadData(token);
  }, [token]);

  const handleAuth = async (e: React.FormEvent) => {
    e.preventDefault();
    await runAction(
      'auth',
      authMode === 'login' ? 'Signing in...' : 'Registering customer...',
      'Authenticating with Customer Go Backend',
      async () => {
        const res =
          authMode === 'register'
            ? await customerApi.register(form)
            : await customerApi.login({ email: form.email, password: form.password });
        localStorage.setItem('cust_token', res.token);
        localStorage.setItem('cust_user', JSON.stringify(res.customer));
        setToken(res.token);
        setUser(res.customer);
        return {
          title: authMode === 'login' ? 'Signed In' : 'Customer Registered',
          detail: `Welcome, ${res.customer.fullName} (${res.customer.id})`,
        };
      }
    );
  };

  const handleLogout = () => {
    localStorage.removeItem('cust_token');
    localStorage.removeItem('cust_user');
    setToken('');
    setUser(null);
  };

  const handleBuy = async (land: Land, sellerId: string) => {
    const qty = buyAmounts[land.landId] || 10;
    await runAction(
      `buy:${land.landId}`,
      `Submitting Land Purchase (${qty} shares)...`,
      'Securing your payment in Escrow & sending request for government verification',
      async () => {
        const tr = await customerApi.initiateTransfer(token, {
          landId: land.landId,
          fromOwnerId: sellerId,
          tokenAmount: qty,
          requestType: 'BUY',
        });
        await loadData();
        return {
          title: `Purchase Request Sent (${tr.transferId})`,
          detail: `$${tr.totalPrice.toLocaleString()} safely held in Escrow (${tr.paymentId}) awaiting State Govt & Registrar approval`,
        };
      }
    );
  };

  const handleDeposit = async (amount: number, key: string) => {
    await runAction(
      key,
      `Depositing $${amount.toLocaleString()}...`,
      'Crediting Mock Payment Wallet',
      async () => {
        await customerApi.depositWallet(token, { amount, remarks: 'Mock Bank Top-up' });
        await loadData();
        return {
          title: 'Deposit Successful',
          detail: `Added $${amount.toLocaleString()} to your available wallet balance`,
        };
      }
    );
  };

  const handleWithdraw = async (e: React.FormEvent) => {
    e.preventDefault();
    const amount = Number(withdrawAmt);
    await runAction(
      'withdraw',
      `Withdrawing $${amount.toLocaleString()}...`,
      'Transferring funds from wallet to Mock Bank',
      async () => {
        await customerApi.withdrawWallet(token, { amount, remarks: 'Withdraw to Mock Bank' });
        await loadData();
        return {
          title: 'Withdrawal Successful',
          detail: `$${amount.toLocaleString()} transferred to your mock bank account`,
        };
      }
    );
  };

  const handleSell = async (e: React.FormEvent) => {
    e.preventDefault();
    const qty = Number(sellForm.tokenAmount);
    await runAction(
      'sell',
      `Submitting Land Sale (${qty} shares)...`,
      'Securing buyer escrow & locking your property shares until approval completes',
      async () => {
        const tr = await customerApi.initiateTransfer(token, {
          landId: sellForm.landId,
          toOwnerId: sellForm.toOwnerId,
          tokenAmount: qty,
          requestType: 'SELL',
        });
        await loadData();
        return {
          title: `Sale Request Sent (${tr.transferId})`,
          detail: `Sent to State Government for approval (Escrow Ref: ${tr.paymentId})`,
        };
      }
    );
  };

  if (!token || !user) {
    return (
      <>
        <BlockingOverlay visible={isBusy} title={busyLabel} detail={busyDetail} />
        <ToastContainer toasts={toast.toasts} onDismiss={toast.dismiss} />
        <div className="card auth-box">
          <div className="card-header">
            <h2 className="card-title">Buyer &amp; Seller {authMode === 'login' ? 'Sign In' : 'Create Account'}</h2>
            <button
              className="btn btn-outline"
              disabled={isBusy}
              onClick={() => setAuthMode(authMode === 'login' ? 'register' : 'login')}
            >
              {authMode === 'login' ? 'New User? Register' : 'Already registered? Sign In'}
            </button>
          </div>
          <form onSubmit={handleAuth}>
            {authMode === 'register' && (
              <>
                <div className="field">
                  <label>Full Name</label>
                  <input required disabled={isBusy} value={form.fullName} onChange={(e) => setForm({ ...form, fullName: e.target.value })} placeholder="Alice Johnson" />
                </div>
                <div className="field">
                  <label>Phone</label>
                  <input disabled={isBusy} value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} placeholder="+1-555-0101" />
                </div>
              </>
            )}
            <div className="field">
              <label>Email</label>
              <input type="email" required disabled={isBusy} value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} placeholder="alice@example.com" />
            </div>
            <div className="field">
              <label>Password</label>
              <input type="password" required disabled={isBusy} value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} placeholder="Min 6 characters" />
            </div>
            <button className="btn btn-primary" style={{ width: '100%' }} type="submit" disabled={isBusy}>
              {busyAction === 'auth' ? (
                <><Loader2 size={16} className="spin" /> Processing...</>
              ) : authMode === 'login' ? (
                'Sign In'
              ) : (
                'Create Account'
              )}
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
      <LandDetailsModal land={selectedLand} onClose={() => setSelectedLand(null)} />

      <div className="pipeline">
        <span>Purchase Steps:</span>
        <span className="badge badge-blue">1. Purchase Request (Escrow Protected)</span> →
        <span className="badge badge-amber">2. State Govt Approval</span> →
        <span className="badge badge-violet">3. Land Registrar Final Check</span> →
        <span className="badge badge-emerald">4. Ownership Updated</span>
      </div>

      <div className="card">
        <div className="card-header">
          <div>
            <h2 className="card-title">Welcome, {user.fullName}</h2>
            <p className="muted mono">Customer ID: {user.id} · {user.email}</p>
          </div>
          <div style={{ display: 'flex', gap: 10 }}>
            <button className="btn btn-outline" onClick={() => loadData()} disabled={loading || isBusy}>
              <RefreshCw size={15} className={loading ? 'spin' : ''} /> Refresh
            </button>
            <button className="btn btn-rose" onClick={handleLogout} disabled={isBusy}>
              <LogOut size={15} /> Logout
            </button>
          </div>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><WalletIcon size={18} /> My Payment Wallet &amp; Protected Escrow</h3>
          <span className="badge badge-emerald">Buyer Protection Escrow</span>
        </div>
        <div className="grid-3">
          <div className="land-card">
            <span className="muted">Available Wallet Balance</span>
            <strong style={{ fontSize: '1.6rem', color: '#6ee7b7' }}>
              ${(wallet?.availableBalance ?? 0).toLocaleString()}
            </strong>
            <span className="muted">Protected in Escrow (pending purchases): <strong>${(wallet?.escrowBalance ?? 0).toLocaleString()}</strong></span>
          </div>
          <div className="land-card">
            <span className="muted">Add Money to Wallet (Demo Deposit)</span>
            <div style={{ display: 'flex', gap: 8 }}>
              <input
                type="number"
                min={1}
                disabled={isBusy}
                value={depositAmt}
                onChange={(e) => setDepositAmt(Number(e.target.value))}
                style={{ flex: 1, padding: '8px', borderRadius: 8, background: '#0b1120', border: '1px solid #334155', color: '#fff' }}
              />
              <button className="btn btn-emerald" disabled={isBusy} onClick={() => handleDeposit(Number(depositAmt), 'deposit-custom')}>
                {busyAction === 'deposit-custom' ? <Loader2 size={15} className="spin" /> : <ArrowDownToLine size={15} />}
                {busyAction === 'deposit-custom' ? 'Processing...' : 'Deposit'}
              </button>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <button className="btn btn-outline" style={{ flex: 1 }} disabled={isBusy} onClick={() => handleDeposit(50000, 'deposit-50k')}>
                {busyAction === 'deposit-50k' ? <Loader2 size={14} className="spin" /> : '+$50k'}
              </button>
              <button className="btn btn-outline" style={{ flex: 1 }} disabled={isBusy} onClick={() => handleDeposit(100000, 'deposit-100k')}>
                {busyAction === 'deposit-100k' ? <Loader2 size={14} className="spin" /> : '+$100k'}
              </button>
            </div>
          </div>
          <form className="land-card" onSubmit={handleWithdraw}>
            <span className="muted">Withdraw Sale Earnings</span>
            <div style={{ display: 'flex', gap: 8 }}>
              <input
                type="number"
                min={1}
                disabled={isBusy}
                value={withdrawAmt}
                onChange={(e) => setWithdrawAmt(Number(e.target.value))}
                style={{ flex: 1, padding: '8px', borderRadius: 8, background: '#0b1120', border: '1px solid #334155', color: '#fff' }}
              />
              <button className="btn btn-primary" type="submit" disabled={isBusy}>
                {busyAction === 'withdraw' ? <Loader2 size={15} className="spin" /> : <ArrowUpFromLine size={15} />}
                {busyAction === 'withdraw' ? 'Processing...' : 'Withdraw'}
              </button>
            </div>
            <span className="muted">Transfers your available balance to bank</span>
          </form>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><ShoppingCart size={18} /> Properties Available for Purchase</h3>
          {landsSource && <span className="badge badge-violet">Verified Registry ({landsSource.toUpperCase()})</span>}
        </div>
        {lands.length === 0 ? (
          <p className="muted">No properties are listed yet. A State Government officer needs to register a property in the State Govt Registry tab first.</p>
        ) : (
          <div className="grid-3">
            {lands.map((land) => {
              const actionKey = `buy:${land.landId}`;
              const eligibleSellers = (land.currentOwners && land.currentOwners.length > 0
                ? land.currentOwners
                : [{ ownerId: land.ownerId, ownerName: land.ownerName, relation: 'SELF', tokens: land.totalTokens }]
              ).filter((o) => o.ownerId !== user.id && o.tokens > 0);
              const selectedSeller = buyFromOwner[land.landId] || eligibleSellers[0]?.ownerId || '';
              const qty = buyAmounts[land.landId] ?? 10;
              const ownershipPct = land.totalTokens > 0 ? ((qty * 100) / land.totalTokens).toFixed(1) : '0';
              const estTotalCost = qty * land.pricePerToken;

              return (
                <div className="land-card" key={land.landId}>
                  <div>
                    <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8 }}>
                      <span className="badge badge-blue">{land.tokenSymbol}</span>
                      <span className="badge badge-emerald">{land.landType || land.status}</span>
                    </div>
                    <h4 style={{ marginBottom: 4 }}>{land.title}</h4>
                    <p className="muted">{land.location}, {land.district}, {land.state}</p>
                    <p className="muted" style={{ marginTop: 6 }}>
                      Khata: <span className="mono">{land.khataNumber || '—'}</span> · Parcel: <span className="mono">{land.parcelNumber}</span>
                    </p>
                    <p className="muted">
                      Current Owners: <strong>{land.currentOwners?.length || 1}</strong> · Past Owners: <strong>{land.previousOwners?.length || 0}</strong>
                    </p>
                    <p style={{ marginTop: 8, fontWeight: 700 }}>
                      ${land.pricePerToken.toLocaleString()} / share · {land.availableTokens} of {land.totalTokens} shares available
                    </p>
                  </div>

                  <button className="btn btn-outline" onClick={() => setSelectedLand(land)}>
                    <Eye size={14} /> View Property Deed &amp; Ownership History
                  </button>

                  {eligibleSellers.length > 0 ? (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                      {eligibleSellers.length > 1 && (
                        <select
                          disabled={isBusy}
                          value={selectedSeller}
                          onChange={(e) => setBuyFromOwner({ ...buyFromOwner, [land.landId]: e.target.value })}
                          style={{ padding: '8px', borderRadius: 8, background: '#0b1120', border: '1px solid #334155', color: '#fff', fontSize: '0.8rem' }}
                        >
                          {eligibleSellers.map((s) => (
                            <option key={s.ownerId} value={s.ownerId}>
                              Buy from {s.ownerName} ({s.relation} · {s.tokens} shares)
                            </option>
                          ))}
                        </select>
                      )}
                      <div className="muted" style={{ fontSize: '0.78rem' }}>
                        Buying <strong>{qty}</strong> shares ({ownershipPct}% of property) = <strong>${estTotalCost.toLocaleString()}</strong>
                      </div>
                      <div style={{ display: 'flex', gap: 8 }}>
                        <input
                          type="number"
                          min={1}
                          disabled={isBusy}
                          max={land.availableTokens || land.totalTokens}
                          value={qty}
                          onChange={(e) => setBuyAmounts({ ...buyAmounts, [land.landId]: Number(e.target.value) })}
                          title="Number of land ownership shares to purchase"
                          style={{ width: 84, padding: '8px', borderRadius: 8, background: '#0b1120', border: '1px solid #334155', color: '#fff' }}
                        />
                        <button className="btn btn-primary" style={{ flex: 1 }} disabled={isBusy} onClick={() => handleBuy(land, selectedSeller)}>
                          {busyAction === actionKey ? (
                            <><Loader2 size={15} className="spin" /> Processing...</>
                          ) : (
                            'Purchase Land'
                          )}
                        </button>
                      </div>
                    </div>
                  ) : (
                    <span className="badge badge-amber">You own 100% of this property</span>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>

      <div className="grid-2">
        <div className="card">
          <div className="card-header">
            <h3 className="card-title"><Coins size={18} /> My Owned Properties</h3>
          </div>
          {myTokens.length === 0 ? (
            <p className="muted">You do not own any property shares yet.</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Property Code</th>
                    <th>Land ID</th>
                    <th>Owned Shares</th>
                    <th>In Pending Sale</th>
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
            <h3 className="card-title"><Send size={18} /> Sell or Transfer My Land</h3>
          </div>
          <form onSubmit={handleSell}>
            <div className="field">
              <label>Select Property You Own</label>
              <select required disabled={isBusy} value={sellForm.landId} onChange={(e) => setSellForm({ ...sellForm, landId: e.target.value })}>
                <option value="">-- Choose one of your properties --</option>
                {myTokens.filter((t) => t.balance > 0).map((t) => (
                  <option key={t.tokenId} value={t.landId}>
                    {t.tokenSymbol} ({t.landId}) — {t.balance} shares available
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Buyer / Recipient</label>
              <select required disabled={isBusy} value={sellForm.toOwnerId} onChange={(e) => setSellForm({ ...sellForm, toOwnerId: e.target.value })}>
                <option value="">-- Choose recipient --</option>
                {customers.filter((c) => c.id !== user.id).map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.fullName} ({c.id})
                  </option>
                ))}
              </select>
            </div>
            <div className="field">
              <label>Number of Shares to Sell / Transfer</label>
              <input type="number" min={1} required disabled={isBusy} value={sellForm.tokenAmount} onChange={(e) => setSellForm({ ...sellForm, tokenAmount: Number(e.target.value) })} />
            </div>
            <button className="btn btn-emerald" type="submit" disabled={isBusy}>
              {busyAction === 'sell' ? <><Loader2 size={15} className="spin" /> Processing...</> : 'Submit Sale / Transfer Request'}
            </button>
          </form>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><ArrowRightLeft size={18} /> My Purchase &amp; Sale Requests (Approval Status)</h3>
        </div>
        {transfers.length === 0 ? (
          <p className="muted">No purchase or sale requests yet.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Request ID</th>
                  <th>Action</th>
                  <th>Property</th>
                  <th>Seller → Buyer</th>
                  <th>Shares</th>
                  <th>Total Price</th>
                  <th>Escrow Payment</th>
                  <th>Approval Status</th>
                  <th>Registry Receipt</th>
                </tr>
              </thead>
              <tbody>
                {transfers.map((tr) => (
                  <tr key={tr.transferId}>
                    <td className="mono">{tr.transferId}</td>
                    <td><span className="badge badge-blue">{tr.requestType === 'BUY' ? 'PURCHASE' : tr.requestType === 'SELL' ? 'SALE' : tr.requestType}</span></td>
                    <td className="mono">{tr.landId}</td>
                    <td className="mono">{tr.fromOwnerId} → {tr.toOwnerId}</td>
                    <td>{tr.tokenAmount}</td>
                    <td>${tr.totalPrice.toLocaleString()}</td>
                    <td>
                      <span className={`badge ${tr.paymentStatus === 'SETTLED' ? 'badge-emerald' : tr.paymentStatus === 'REFUNDED' ? 'badge-rose' : 'badge-amber'}`}>
                        {tr.paymentStatus || 'NONE'}
                      </span>
                    </td>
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
                        {tr.status === 'INITIATED'
                          ? 'Waiting for State Govt'
                          : tr.status === 'STATE_APPROVED'
                          ? 'State Approved · Pending Registrar'
                          : tr.status === 'COMPLETED'
                          ? 'Ownership Transferred'
                          : tr.status === 'REJECTED'
                          ? 'Rejected · Refunded'
                          : tr.status}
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

      <div className="card">
        <div className="card-header">
          <h3 className="card-title"><WalletIcon size={18} /> Wallet &amp; Escrow Transaction History</h3>
        </div>
        {walletTxs.length === 0 ? (
          <p className="muted">No deposits, withdrawals, or escrow settlements yet.</p>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Payment ID</th>
                  <th>Type</th>
                  <th>From → To</th>
                  <th>Amount</th>
                  <th>Status</th>
                  <th>Transfer</th>
                  <th>Provider Ref</th>
                </tr>
              </thead>
              <tbody>
                {walletTxs.map((pt) => (
                  <tr key={pt.paymentId}>
                    <td className="mono">{pt.paymentId}</td>
                    <td><span className="badge badge-blue">{pt.txType}</span></td>
                    <td className="mono">{pt.fromOwnerId} → {pt.toOwnerId}</td>
                    <td><strong>${pt.amount.toLocaleString()}</strong></td>
                    <td><span className="badge badge-emerald">{pt.status}</span></td>
                    <td className="mono">{pt.transferId || '—'}</td>
                    <td className="mono">{pt.providerRef}</td>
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
