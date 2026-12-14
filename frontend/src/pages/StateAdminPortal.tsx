import React, { useEffect, useState } from 'react';
import { Landmark, PlusCircle, CheckCircle2, XCircle, RefreshCw, LogOut, Loader2, Eye, Trash2, Users, History } from 'lucide-react';
import { customerApi, stateApi } from '../api/client';
import { BlockingOverlay, ToastContainer, useToast } from '../components/Toast';
import { LandDetailsModal } from '../components/LandDetailsModal';
import { CurrentOwnerShare, CustomerUser, Land, OwnershipHistoryRecord, TransferItem } from '../types';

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
  const [selectedLand, setSelectedLand] = useState<Land | null>(null);

  const [landForm, setLandForm] = useState({
    parcelNumber: 'P-101',
    surveyNumber: 'SRV-2026-01',
    khataNumber: 'KH-104',
    khesraNumber: 'KS-552',
    deedNumber: 'DEED-2026-01',
    registryOffice: 'Sub-Registrar Sadar',
    landType: 'RESIDENTIAL',
    title: 'Emerald Valley Residential Plot',
    location: 'Plot 14, Tech Park Road',
    circle: 'Sadar Circle',
    district: 'Austin',
    state: 'Texas',
    pinCode: '78701',
    areaSqFt: 4800,
    areaUnit: 'SQ_FT',
    north: '20ft Main Road',
    south: 'Plot 15',
    east: 'Green Park',
    west: 'Plot 13',
    encumbranceStatus: 'CLEAR',
    valuation: 240000,
    pricePerToken: 2400,
    totalTokens: 100,
    ownerId: '',
    ownerName: '',
  });

  const [multiOwnerMode, setMultiOwnerMode] = useState(false);
  const [coOwners, setCoOwners] = useState<CurrentOwnerShare[]>([
    { ownerId: '', ownerName: '', relation: 'FATHER', parentOwnerId: '', tokens: 40 },
  ]);
  const [pastOwners, setPastOwners] = useState<OwnershipHistoryRecord[]>([]);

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
    const totalTokensNum = Number(landForm.totalTokens);
    if (multiOwnerMode) {
      const sum = coOwners.reduce((acc, o) => acc + Number(o.tokens || 0), 0);
      if (sum !== totalTokensNum) {
        toast.push('error', 'Token Split Mismatch', `Co-owners tokens sum (${sum}) must equal Total Tokens (${totalTokensNum}).`);
        return;
      }
    }

    await runAction(
      'create-land',
      'Creating Real-World Land & Minting Tokens on Fabric...',
      'Submitting StateContract:CreateLand (with hierarchy & history) to both peers via Raft Orderer',
      async () => {
        const payload: any = {
          parcelNumber: landForm.parcelNumber,
          surveyNumber: landForm.surveyNumber,
          khataNumber: landForm.khataNumber,
          khesraNumber: landForm.khesraNumber,
          deedNumber: landForm.deedNumber,
          registryOffice: landForm.registryOffice,
          landType: landForm.landType,
          title: landForm.title,
          location: landForm.location,
          circle: landForm.circle,
          district: landForm.district,
          state: landForm.state,
          pinCode: landForm.pinCode,
          areaSqFt: Number(landForm.areaSqFt),
          areaUnit: landForm.areaUnit,
          boundaries: {
            north: landForm.north,
            south: landForm.south,
            east: landForm.east,
            west: landForm.west,
          },
          encumbranceStatus: landForm.encumbranceStatus,
          valuation: Number(landForm.valuation),
          pricePerToken: Number(landForm.pricePerToken),
          totalTokens: totalTokensNum,
          ownerId: multiOwnerMode ? coOwners[0]?.ownerId : landForm.ownerId,
          ownerName: multiOwnerMode ? coOwners[0]?.ownerName : landForm.ownerName,
          currentOwners: multiOwnerMode
            ? coOwners.map((co) => ({ ...co, tokens: Number(co.tokens) }))
            : undefined,
          previousOwners: pastOwners.length > 0 ? pastOwners : undefined,
        };

        const created = await stateApi.createLand(token, payload);
        await loadData();
        return {
          title: `Land Created (${created.landId})`,
          detail: `Minted ${created.totalTokens} ${created.tokenSymbol} tokens across ${created.currentOwners?.length || 1} owner(s)`,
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
              <input type="email" required disabled={isBusy} value={creds.email} onChange={(e) => setCreds({ ...creds, email: e.target.value })} />
            </div>
            <div className="field">
              <label>Password</label>
              <input type="password" required disabled={isBusy} value={creds.password} onChange={(e) => setCreds({ ...creds, password: e.target.value })} placeholder="Admin@123" />
            </div>
            <button className="btn btn-primary" style={{ width: '100%' }} type="submit" disabled={isBusy}>
              {busyAction === 'login' ? <><Loader2 size={16} className="spin" /> Signing In...</> : 'Sign In as State Gov Admin'}
            </button>
          </form>
        </div>
      </>
    );
  }

  const assignedSum = coOwners.reduce((acc, o) => acc + Number(o.tokens || 0), 0);

  return (
    <div>
      <BlockingOverlay visible={isBusy} title={busyLabel} detail={busyDetail} />
      <ToastContainer toasts={toast.toasts} onDismiss={toast.dismiss} />
      <LandDetailsModal land={selectedLand} onClose={() => setSelectedLand(null)} />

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
          <h3 className="card-title"><PlusCircle size={18} /> Create Real-World Land & Ownership Hierarchy (StateGovMSP Only)</h3>
          <span className="badge badge-emerald">StateContract:CreateLand</span>
        </div>
        <form onSubmit={handleCreateLand}>
          <div className="form-grid">
            <div className="field">
              <label>Parcel / Plot Number</label>
              <input required disabled={isBusy} value={landForm.parcelNumber} onChange={(e) => setLandForm({ ...landForm, parcelNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Survey Number</label>
              <input required disabled={isBusy} value={landForm.surveyNumber} onChange={(e) => setLandForm({ ...landForm, surveyNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Khata Number</label>
              <input disabled={isBusy} value={landForm.khataNumber} onChange={(e) => setLandForm({ ...landForm, khataNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Khesra Number</label>
              <input disabled={isBusy} value={landForm.khesraNumber} onChange={(e) => setLandForm({ ...landForm, khesraNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Deed Number</label>
              <input disabled={isBusy} value={landForm.deedNumber} onChange={(e) => setLandForm({ ...landForm, deedNumber: e.target.value })} />
            </div>
            <div className="field">
              <label>Registry Office</label>
              <input disabled={isBusy} value={landForm.registryOffice} onChange={(e) => setLandForm({ ...landForm, registryOffice: e.target.value })} />
            </div>
            <div className="field">
              <label>Land Type</label>
              <select disabled={isBusy} value={landForm.landType} onChange={(e) => setLandForm({ ...landForm, landType: e.target.value })}>
                <option value="RESIDENTIAL">RESIDENTIAL</option>
                <option value="AGRICULTURAL">AGRICULTURAL</option>
                <option value="COMMERCIAL">COMMERCIAL</option>
                <option value="INDUSTRIAL">INDUSTRIAL</option>
              </select>
            </div>
            <div className="field">
              <label>Encumbrance Status</label>
              <select disabled={isBusy} value={landForm.encumbranceStatus} onChange={(e) => setLandForm({ ...landForm, encumbranceStatus: e.target.value })}>
                <option value="CLEAR">CLEAR</option>
                <option value="MORTGAGED">MORTGAGED</option>
                <option value="DISPUTED">DISPUTED</option>
              </select>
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
              <label>Circle / Taluka</label>
              <input disabled={isBusy} value={landForm.circle} onChange={(e) => setLandForm({ ...landForm, circle: e.target.value })} />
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
              <label>Pin Code</label>
              <input disabled={isBusy} value={landForm.pinCode} onChange={(e) => setLandForm({ ...landForm, pinCode: e.target.value })} />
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
              <label>North Boundary</label>
              <input disabled={isBusy} value={landForm.north} onChange={(e) => setLandForm({ ...landForm, north: e.target.value })} />
            </div>
            <div className="field">
              <label>South Boundary</label>
              <input disabled={isBusy} value={landForm.south} onChange={(e) => setLandForm({ ...landForm, south: e.target.value })} />
            </div>
            <div className="field">
              <label>East Boundary</label>
              <input disabled={isBusy} value={landForm.east} onChange={(e) => setLandForm({ ...landForm, east: e.target.value })} />
            </div>
            <div className="field">
              <label>West Boundary</label>
              <input disabled={isBusy} value={landForm.west} onChange={(e) => setLandForm({ ...landForm, west: e.target.value })} />
            </div>
          </div>

          <div className="card" style={{ background: '#0f172a', marginTop: 12 }}>
            <div className="card-header" style={{ marginBottom: 12 }}>
              <h4 className="card-title" style={{ fontSize: '0.95rem' }}><Users size={16} /> Current Owners & Family Hierarchy</h4>
              <button
                type="button"
                className="btn btn-outline"
                disabled={isBusy}
                onClick={() => setMultiOwnerMode(!multiOwnerMode)}
              >
                {multiOwnerMode ? 'Switch to Single Owner' : 'Enable Multi-Owner / Family Hierarchy (Father + Sons)'}
              </button>
            </div>

            {!multiOwnerMode ? (
              <div className="form-grid">
                <div className="field">
                  <label>Initial Owner Customer</label>
                  <select
                    disabled={isBusy}
                    value={landForm.ownerId}
                    onChange={(e) => {
                      const found = customers.find((c) => c.id === e.target.value);
                      setLandForm({ ...landForm, ownerId: e.target.value, ownerName: found ? found.fullName : landForm.ownerName });
                    }}
                  >
                    <option value="">-- Select Registered Customer or Enter Below --</option>
                    {customers.map((c) => (
                      <option key={c.id} value={c.id}>{c.fullName} ({c.id})</option>
                    ))}
                  </select>
                </div>
                <div className="field">
                  <label>Owner ID</label>
                  <input required disabled={isBusy} value={landForm.ownerId} onChange={(e) => setLandForm({ ...landForm, ownerId: e.target.value })} placeholder="CUST-..." />
                </div>
                <div className="field">
                  <label>Owner Name</label>
                  <input required disabled={isBusy} value={landForm.ownerName} onChange={(e) => setLandForm({ ...landForm, ownerName: e.target.value })} placeholder="Alice Johnson" />
                </div>
              </div>
            ) : (
              <div>
                <p className="muted" style={{ marginBottom: 10 }}>
                  Assigned Tokens: <strong>{assignedSum}</strong> / {landForm.totalTokens} (must match Total Tokens)
                </p>
                {coOwners.map((co, idx) => (
                  <div className="form-grid" key={idx} style={{ paddingBottom: 10, marginBottom: 10, borderBottom: '1px solid #1e293b' }}>
                    <div className="field">
                      <label>Customer</label>
                      <select
                        disabled={isBusy}
                        value={co.ownerId}
                        onChange={(e) => {
                          const found = customers.find((c) => c.id === e.target.value);
                          const copy = [...coOwners];
                          copy[idx] = { ...co, ownerId: e.target.value, ownerName: found ? found.fullName : co.ownerName };
                          setCoOwners(copy);
                        }}
                      >
                        <option value="">-- Pick or type ID --</option>
                        {customers.map((c) => (
                          <option key={c.id} value={c.id}>{c.fullName} ({c.id})</option>
                        ))}
                      </select>
                    </div>
                    <div className="field">
                      <label>Owner ID</label>
                      <input
                        required
                        disabled={isBusy}
                        value={co.ownerId}
                        onChange={(e) => {
                          const copy = [...coOwners];
                          copy[idx] = { ...co, ownerId: e.target.value };
                          setCoOwners(copy);
                        }}
                      />
                    </div>
                    <div className="field">
                      <label>Name</label>
                      <input
                        required
                        disabled={isBusy}
                        value={co.ownerName}
                        onChange={(e) => {
                          const copy = [...coOwners];
                          copy[idx] = { ...co, ownerName: e.target.value };
                          setCoOwners(copy);
                        }}
                      />
                    </div>
                    <div className="field">
                      <label>Relation</label>
                      <select
                        disabled={isBusy}
                        value={co.relation}
                        onChange={(e) => {
                          const copy = [...coOwners];
                          copy[idx] = { ...co, relation: e.target.value };
                          setCoOwners(copy);
                        }}
                      >
                        <option value="FATHER">FATHER</option>
                        <option value="MOTHER">MOTHER</option>
                        <option value="SON">SON</option>
                        <option value="DAUGHTER">DAUGHTER</option>
                        <option value="SPOUSE">SPOUSE</option>
                        <option value="JOINT_HOLDER">JOINT_HOLDER</option>
                        <option value="SELF">SELF</option>
                      </select>
                    </div>
                    <div className="field">
                      <label>Parent Owner ID (Hierarchy)</label>
                      <input
                        disabled={isBusy}
                        placeholder="Optional (e.g. Father ID)"
                        value={co.parentOwnerId || ''}
                        onChange={(e) => {
                          const copy = [...coOwners];
                          copy[idx] = { ...co, parentOwnerId: e.target.value };
                          setCoOwners(copy);
                        }}
                      />
                    </div>
                    <div className="field">
                      <label>Tokens</label>
                      <div style={{ display: 'flex', gap: 6 }}>
                        <input
                          type="number"
                          min={1}
                          required
                          disabled={isBusy}
                          style={{ flex: 1 }}
                          value={co.tokens}
                          onChange={(e) => {
                            const copy = [...coOwners];
                            copy[idx] = { ...co, tokens: Number(e.target.value) };
                            setCoOwners(copy);
                          }}
                        />
                        {coOwners.length > 1 && (
                          <button
                            type="button"
                            className="btn btn-rose"
                            disabled={isBusy}
                            onClick={() => setCoOwners(coOwners.filter((_, i) => i !== idx))}
                          >
                            <Trash2 size={14} />
                          </button>
                        )}
                      </div>
                    </div>
                  </div>
                ))}
                <button
                  type="button"
                  className="btn btn-outline"
                  disabled={isBusy}
                  onClick={() => setCoOwners([...coOwners, { ownerId: '', ownerName: '', relation: 'SON', parentOwnerId: coOwners[0]?.ownerId || '', tokens: 15 }])}
                >
                  + Add Co-Owner / Heir
                </button>
              </div>
            )}
          </div>

          <div className="card" style={{ background: '#0f172a', marginTop: 12 }}>
            <div className="card-header" style={{ marginBottom: 10 }}>
              <h4 className="card-title" style={{ fontSize: '0.95rem' }}><History size={16} /> Seed Previous Paper-Era Owners ({pastOwners.length})</h4>
              <button
                type="button"
                className="btn btn-outline"
                disabled={isBusy}
                onClick={() =>
                  setPastOwners([
                    ...pastOwners,
                    {
                      ownerId: `HIST-${pastOwners.length + 1}`,
                      ownerName: `Historical Owner ${pastOwners.length + 1}`,
                      relation: 'PREVIOUS_DEED_HOLDER',
                      tokensHeld: Number(landForm.totalTokens),
                      sharePercent: 100,
                      deedNumber: `OLD-DEED-${1990 + pastOwners.length}`,
                      acquiredAt: '1995-01-01T00:00:00Z',
                      transferredAt: '2010-01-01T00:00:00Z',
                      txId: 'paper-archive',
                    },
                  ])
                }
              >
                + Add Historical Owner
              </button>
            </div>
            {pastOwners.length === 0 ? (
              <p className="muted">Optional: add prior paper-record owners (supports 10–12+ past owners) to migrate history onto Fabric.</p>
            ) : (
              pastOwners.map((p, idx) => (
                <div className="form-grid" key={idx} style={{ marginBottom: 8 }}>
                  <div className="field">
                    <label>Past Owner Name</label>
                    <input
                      disabled={isBusy}
                      value={p.ownerName}
                      onChange={(e) => {
                        const copy = [...pastOwners];
                        copy[idx] = { ...p, ownerName: e.target.value };
                        setPastOwners(copy);
                      }}
                    />
                  </div>
                  <div className="field">
                    <label>Old Deed #</label>
                    <input
                      disabled={isBusy}
                      value={p.deedNumber || ''}
                      onChange={(e) => {
                        const copy = [...pastOwners];
                        copy[idx] = { ...p, deedNumber: e.target.value };
                        setPastOwners(copy);
                      }}
                    />
                  </div>
                  <div className="field" style={{ justifyContent: 'flex-end' }}>
                    <button
                      type="button"
                      className="btn btn-rose"
                      disabled={isBusy}
                      onClick={() => setPastOwners(pastOwners.filter((_, i) => i !== idx))}
                    >
                      <Trash2 size={14} /> Remove
                    </button>
                  </div>
                </div>
              ))
            )}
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
                <th>Co-Owners</th>
                <th>Past Owners</th>
                <th>Tokens</th>
                <th>Status</th>
                <th>Details</th>
              </tr>
            </thead>
            <tbody>
              {lands.map((l) => (
                <tr key={l.landId}>
                  <td className="mono">{l.landId}</td>
                  <td className="mono">{l.tokenSymbol}</td>
                  <td>{l.title}</td>
                  <td>{l.currentOwners?.length || 1} ({l.ownerName})</td>
                  <td>{l.previousOwners?.length || 0}</td>
                  <td>{l.availableTokens} / {l.totalTokens}</td>
                  <td><span className="badge badge-blue">{l.status}</span></td>
                  <td>
                    <button className="btn btn-outline" onClick={() => setSelectedLand(l)}>
                      <Eye size={14} /> View Deed & Tree
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
