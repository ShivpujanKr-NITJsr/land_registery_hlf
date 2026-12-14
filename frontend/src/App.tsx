import React, { useState } from 'react';
import { Building2, User, Landmark, ShieldCheck, Terminal } from 'lucide-react';
import { CustomerPortal } from './pages/CustomerPortal';
import { StateAdminPortal } from './pages/StateAdminPortal';
import { OperatorAdminPortal } from './pages/OperatorAdminPortal';
import { FlowDebuggerModal } from './components/FlowDebuggerModal';

type PortalTab = 'customer' | 'state' | 'operator';

export const App: React.FC = () => {
  const [tab, setTab] = useState<PortalTab>('customer');
  const [showFlow, setShowFlow] = useState(false);

  return (
    <div className="app-shell">
      <FlowDebuggerModal open={showFlow} onClose={() => setShowFlow(false)} />

      <header className="topbar">
        <div className="brand">
          <div className="brand-icon">
            <Building2 size={22} color="#fff" />
          </div>
          <div>
            <h1>TerraChain Land Registry</h1>
            <p>Hyperledger Fabric · 2 Orgs (StateGovMSP & LandOperatorMSP) · CouchDB · 4 MariaDBs · KeyDB</p>
          </div>
        </div>

        <nav className="role-tabs">
          <button
            className={`role-tab ${tab === 'customer' ? 'active' : ''}`}
            onClick={() => setTab('customer')}
          >
            <User size={16} /> Customer Portal
          </button>
          <button
            className={`role-tab ${tab === 'state' ? 'active' : ''}`}
            onClick={() => setTab('state')}
          >
            <Landmark size={16} /> State Govt Admin
          </button>
          <button
            className={`role-tab ${tab === 'operator' ? 'active' : ''}`}
            onClick={() => setTab('operator')}
          >
            <ShieldCheck size={16} /> Land Operator Admin
          </button>
          <button
            className="role-tab"
            onClick={() => setShowFlow(true)}
            title="View full system & HLF flow debugger guide"
          >
            <Terminal size={16} /> Flow & HLF Guide
          </button>
        </nav>
      </header>

      <main>
        {tab === 'customer' && <CustomerPortal />}
        {tab === 'state' && <StateAdminPortal />}
        {tab === 'operator' && <OperatorAdminPortal />}
      </main>
    </div>
  );
};

export default App;
