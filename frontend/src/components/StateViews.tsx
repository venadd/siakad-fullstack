import { AlertCircle, Inbox, Loader2, RefreshCw } from 'lucide-react';
import type { StatusMahasiswa } from '../types/domain';

interface LoadingStateProps {
  message?: string;
  rows?: number;
}

export function LoadingState({
  message = 'Memuat data akademik...',
  rows = 4,
}: LoadingStateProps) {
  return (
    <div
      role="status"
      aria-live="polite"
      className="card"
      style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: '10px', color: 'var(--color-text-secondary)' }}>
        <Loader2 size={18} color="#234B87" />
        <span style={{ fontSize: '14px', fontWeight: 500 }}>{message}</span>
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: '10px' }}>
        {Array.from({ length: rows }).map((_, i) => (
          <div
            key={i}
            className="skeleton-line"
            style={{ width: i % 2 === 0 ? '100%' : '82%' }}
          />
        ))}
      </div>
    </div>
  );
}

interface ErrorStateProps {
  message: string;
  onRetry?: () => void;
}

export function ErrorState({ message, onRetry }: ErrorStateProps) {
  return (
    <div
      role="alert"
      className="card"
      style={{
        borderColor: '#FECACA',
        backgroundColor: '#FEF2F2',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '32px',
        gap: '12px',
        textAlign: 'center',
      }}
    >
      <AlertCircle size={26} color="#DC2626" />
      <div style={{ fontSize: '15px', fontWeight: 600, color: '#991B1B' }}>
        Gagal Memuat Data
      </div>
      <p style={{ margin: 0, fontSize: '14px', color: 'var(--color-text-primary)', maxWidth: '520px' }}>
        {message}
      </p>
      {onRetry && (
        <button type="button" onClick={onRetry} className="btn btn-primary">
          <RefreshCw size={16} />
          Coba Lagi
        </button>
      )}
    </div>
  );
}

interface EmptyStateProps {
  title: string;
  description: string;
  actionLabel?: string;
  onAction?: () => void;
}

export function EmptyState({ title, description, actionLabel, onAction }: EmptyStateProps) {
  return (
    <div
      className="card"
      style={{
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '40px 24px',
        textAlign: 'center',
        gap: '8px',
      }}
    >
      <Inbox size={30} color="#94A3B8" />
      <h3 style={{ margin: '4px 0 0', fontSize: '16px', fontWeight: 600 }}>{title}</h3>
      <p style={{ margin: 0, fontSize: '14px', color: 'var(--color-text-secondary)', maxWidth: '460px' }}>
        {description}
      </p>
      {actionLabel && onAction && (
        <button
          type="button"
          onClick={onAction}
          className="btn btn-primary"
          style={{ marginTop: '8px' }}
        >
          {actionLabel}
        </button>
      )}
    </div>
  );
}

const STATUS_STYLE: Record<StatusMahasiswa, { bg: string; fg: string; label: string }> = {
  aktif: { bg: '#DCFCE7', fg: '#166534', label: 'Aktif' },
  cuti: { bg: '#FEF3C7', fg: '#92400E', label: 'Cuti' },
  lulus: { bg: '#DBEAFE', fg: '#1E40AF', label: 'Lulus' },
  dropout: { bg: '#FEE2E2', fg: '#991B1B', label: 'Dropout' },
};

export function StatusBadge({ status }: { status: StatusMahasiswa }) {
  const cfg = STATUS_STYLE[status];
  return (
    <span
      style={{
        display: 'inline-block',
        padding: '3px 10px',
        borderRadius: '999px',
        fontSize: '12px',
        fontWeight: 600,
        backgroundColor: cfg.bg,
        color: cfg.fg,
      }}
    >
      {cfg.label}
    </span>
  );
}

interface ConfirmDialogProps {
  open: boolean;
  title: string;
  description: string;
  confirmLabel?: string;
  isPending?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmDialog({
  open,
  title,
  description,
  confirmLabel = 'Hapus',
  isPending = false,
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  if (!open) return null;

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true">
      <div className="modal-panel" style={{ maxWidth: '440px' }}>
        <h3 style={{ margin: '0 0 8px', fontSize: '18px', fontWeight: 600 }}>{title}</h3>
        <p style={{ margin: '0 0 20px', fontSize: '14px', color: 'var(--color-text-secondary)' }}>
          {description}
        </p>
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
          <button type="button" className="btn btn-secondary" onClick={onCancel} disabled={isPending}>
            Batal
          </button>
          <button type="button" className="btn btn-danger" onClick={onConfirm} disabled={isPending}>
            {isPending ? 'Memproses...' : confirmLabel}
          </button>
        </div>
      </div>
    </div>
  );
}
