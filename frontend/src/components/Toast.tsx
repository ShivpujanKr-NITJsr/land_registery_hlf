import React from 'react';
import { CheckCircle2, AlertCircle, Loader2, X } from 'lucide-react';

export interface ToastMessage {
  id: number;
  type: 'info' | 'success' | 'error';
  title: string;
  detail?: string;
}

interface ToastContainerProps {
  toasts: ToastMessage[];
  onDismiss: (id: number) => void;
}

export const ToastContainer: React.FC<ToastContainerProps> = ({ toasts, onDismiss }) => {
  if (toasts.length === 0) return null;

  return (
    <div className="toast-stack" aria-live="polite">
      {toasts.map((t) => (
        <div key={t.id} className={`toast toast-${t.type}`}>
          <div className="toast-icon">
            {t.type === 'info' && <Loader2 size={18} className="spin" />}
            {t.type === 'success' && <CheckCircle2 size={18} />}
            {t.type === 'error' && <AlertCircle size={18} />}
          </div>
          <div className="toast-body">
            <div className="toast-title">{t.title}</div>
            {t.detail && <div className="toast-detail">{t.detail}</div>}
          </div>
          <button className="toast-close" onClick={() => onDismiss(t.id)} aria-label="Close notification">
            <X size={14} />
          </button>
        </div>
      ))}
    </div>
  );
};

export const BlockingOverlay: React.FC<{ visible: boolean; title: string; detail?: string }> = ({
  visible,
  title,
  detail,
}) => {
  if (!visible) return null;
  return (
    <div className="busy-overlay" role="status" aria-live="assertive" aria-busy="true">
      <div className="busy-modal">
        <Loader2 size={32} className="spin" style={{ color: '#60a5fa' }} />
        <div className="busy-modal-title">{title || 'Processing Transaction...'}</div>
        <div className="busy-modal-detail">
          {detail || 'Waiting for Hyperledger Fabric peers, Raft orderer, and payment settlement. Actions are locked until complete.'}
        </div>
      </div>
    </div>
  );
};

export function useToast() {
  const [toasts, setToasts] = React.useState<ToastMessage[]>([]);

  const dismiss = React.useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id));
  }, []);

  const push = React.useCallback(
    (type: ToastMessage['type'], title: string, detail?: string, autoCloseMs = 5000): number => {
      const id = Date.now() + Math.floor(Math.random() * 1000);
      setToasts((prev) => [...prev.slice(-3), { id, type, title, detail }]);
      if (autoCloseMs > 0) {
        window.setTimeout(() => dismiss(id), autoCloseMs);
      }
      return id;
    },
    [dismiss]
  );

  const replace = React.useCallback(
    (oldId: number, type: ToastMessage['type'], title: string, detail?: string, autoCloseMs = 5000) => {
      dismiss(oldId);
      return push(type, title, detail, autoCloseMs);
    },
    [dismiss, push]
  );

  return { toasts, push, replace, dismiss };
}
