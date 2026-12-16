import React from 'react';
import { X, Users, History, MapPin, FileText, GitBranch } from 'lucide-react';
import { CurrentOwnerShare, Land } from '../types';

interface Props {
  land: Land | null;
  onClose: () => void;
}

export const LandDetailsModal: React.FC<Props> = ({ land, onClose }) => {
  if (!land) return null;

  const currentOwners = land.currentOwners || [];
  const previousOwners = land.previousOwners || [];

  // Build parent -> children hierarchy for display
  const roots = currentOwners.filter((o) => !o.parentOwnerId || !currentOwners.some((p) => p.ownerId === o.parentOwnerId));
  const childrenOf = (parentId: string): CurrentOwnerShare[] =>
    currentOwners.filter((o) => o.parentOwnerId === parentId);

  return (
    <div className="busy-overlay" style={{ cursor: 'default' }} onClick={onClose}>
      <div
        className="card"
        style={{
          maxWidth: 860,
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
            <h3 className="card-title"><FileText size={18} /> {land.title} ({land.tokenSymbol})</h3>
            <p className="muted mono">Land ID: {land.landId} · Deed: {land.deedNumber || '—'} · Encumbrance: {land.encumbranceStatus || 'CLEAR'}</p>
          </div>
          <button className="btn btn-outline" onClick={onClose}>
            <X size={16} /> Close
          </button>
        </div>

        <div className="grid-2" style={{ marginBottom: 16 }}>
          <div className="land-card">
            <h4 className="card-title" style={{ fontSize: '0.92rem' }}><MapPin size={15} /> Real-World Registry Details</h4>
            <p className="muted">Khata: <strong className="mono">{land.khataNumber || '—'}</strong> · Khesra/Plot: <strong className="mono">{land.khesraNumber || land.parcelNumber}</strong></p>
            <p className="muted">Survey: <span className="mono">{land.surveyNumber}</span> · Type: <span className="badge badge-blue">{land.landType || 'RESIDENTIAL'}</span></p>
            <p className="muted">Location: {land.location}{land.circle ? `, ${land.circle}` : ''}, {land.district}, {land.state} {land.pinCode || ''}</p>
            <p className="muted">Registry Office: {land.registryOffice || 'State Sub-Registrar'}</p>
            <p className="muted">Area: <strong>{land.areaSqFt}</strong> {land.areaUnit || 'SQ_FT'} · Valuation: <strong>${land.valuation.toLocaleString()}</strong></p>
          </div>

          <div className="land-card">
            <h4 className="card-title" style={{ fontSize: '0.92rem' }}>Boundaries (Chauhaddi)</h4>
            <p className="muted"><strong>North:</strong> {land.boundaries?.north || '—'}</p>
            <p className="muted"><strong>South:</strong> {land.boundaries?.south || '—'}</p>
            <p className="muted"><strong>East:</strong> {land.boundaries?.east || '—'}</p>
            <p className="muted"><strong>West:</strong> {land.boundaries?.west || '—'}</p>
            <p className="muted">Total Ownership Shares: <strong>{land.totalTokens} shares</strong> (${land.pricePerToken.toLocaleString()}/share)</p>
          </div>
        </div>

        <div className="card" style={{ background: '#0f172a', marginBottom: 16 }}>
          <div className="card-header" style={{ marginBottom: 10 }}>
            <h4 className="card-title" style={{ fontSize: '0.95rem' }}><Users size={16} /> Current Owners & Co-Owner Hierarchy ({currentOwners.length})</h4>
          </div>
          {currentOwners.length === 0 ? (
            <p className="muted">Primary Owner: {land.ownerName} ({land.ownerId})</p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {roots.map((root) => {
                const heirs = childrenOf(root.ownerId);
                return (
                  <div key={root.ownerId} style={{ border: '1px solid #334155', borderRadius: 10, padding: 12 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', flexWrap: 'wrap', gap: 8 }}>
                      <div>
                        <strong>{root.ownerName}</strong> <span className="mono muted">({root.ownerId})</span>{' '}
                        <span className="badge badge-violet">{root.relation}</span>
                      </div>
                      <div>
                        <strong>{root.tokens} shares</strong> ({root.sharePercent ?? ((root.tokens * 100) / land.totalTokens).toFixed(2)}%)
                      </div>
                    </div>
                    {heirs.length > 0 && (
                      <div style={{ marginTop: 10, paddingLeft: 18, borderLeft: '2px dashed #475569', display: 'flex', flexDirection: 'column', gap: 6 }}>
                        {heirs.map((child) => (
                          <div key={child.ownerId} style={{ display: 'flex', justifyContent: 'space-between', flexWrap: 'wrap', gap: 8 }}>
                            <div>
                              <GitBranch size={13} style={{ marginRight: 6, verticalAlign: 'middle' }} />
                              <strong>{child.ownerName}</strong> <span className="mono muted">({child.ownerId})</span>{' '}
                              <span className="badge badge-blue">{child.relation}</span>
                              <span className="muted" style={{ marginLeft: 6, fontSize: '0.75rem' }}>under {root.ownerName}</span>
                            </div>
                            <div>
                              <strong>{child.tokens} shares</strong> ({child.sharePercent ?? ((child.tokens * 100) / land.totalTokens).toFixed(2)}%)
                            </div>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </div>

        <div className="card" style={{ background: '#0f172a', marginBottom: 0 }}>
          <div className="card-header" style={{ marginBottom: 10 }}>
            <h4 className="card-title" style={{ fontSize: '0.95rem' }}><History size={16} /> Previous Owners History ({previousOwners.length})</h4>
          </div>
          {previousOwners.length === 0 ? (
            <p className="muted">No previous owners recorded yet (newly registered property).</p>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>#</th>
                    <th>Owner</th>
                    <th>Relation</th>
                    <th>Shares Held</th>
                    <th>Deed #</th>
                    <th>Transferred At</th>
                    <th>Receipt #</th>
                  </tr>
                </thead>
                <tbody>
                  {previousOwners.map((p, idx) => (
                    <tr key={`${p.ownerId}-${idx}`}>
                      <td>{idx + 1}</td>
                      <td>{p.ownerName} (<span className="mono">{p.ownerId}</span>)</td>
                      <td><span className="badge badge-amber">{p.relation}</span></td>
                      <td>{p.tokensHeld} ({p.sharePercent}%)</td>
                      <td className="mono">{p.deedNumber || '—'}</td>
                      <td className="muted">{p.transferredAt ? new Date(p.transferredAt).toLocaleDateString() : '—'}</td>
                      <td className="mono">{p.txId ? p.txId.slice(0, 12) + '...' : '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
