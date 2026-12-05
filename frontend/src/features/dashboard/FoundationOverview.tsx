import { GraduationCap, Server } from 'lucide-react';
import { EmptyState, ErrorState, LoadingState } from '../../components/StateViews';
import { useHealth } from '../../hooks/useHealth';

export function FoundationOverview() {
  const { data, isLoading, isError, error, refetch } = useHealth();

  return (
    <div style={{ minHeight: '100vh', padding: '32px', maxWidth: '960px', margin: '0 auto' }}>
      <header
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '20px 24px',
          backgroundColor: 'var(--color-primary)',
          color: '#FFFFFF',
          borderRadius: '12px',
          marginBottom: '24px',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
          <GraduationCap size={28} color="#F2C65C" />
          <div>
            <h1 style={{ margin: 0, fontSize: '20px', fontWeight: 700 }}>
              SIAKAD Program Studi Kedokteran
            </h1>
            <p style={{ margin: 0, fontSize: '13px', color: '#EAF1FA' }}>
              Fondasi Sistem Informasi Akademik — Fase 2
            </p>
          </div>
        </div>
      </header>

      <section>
        {isLoading && <LoadingState message="Memeriksa koneksi ke layanan API..." />}

        {isError && (
          <ErrorState
            message={
              error instanceof Error
                ? error.message
                : 'Gagal terhubung ke server API.'
            }
            onRetry={() => {
              void refetch();
            }}
          />
        )}

        {!isLoading && !isError && !data && (
          <EmptyState
            title="Status Layanan Tidak Tersedia"
            description="Belum ada respons status dari backend."
          />
        )}

        {!isLoading && !isError && data && (
          <div
            style={{
              backgroundColor: 'var(--color-surface)',
              border: '1px solid var(--color-border)',
              borderRadius: '12px',
              padding: '24px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
              <Server size={22} color="#234B87" />
              <div>
                <h2 style={{ margin: 0, fontSize: '16px', fontWeight: 600 }}>
                  Koneksi Backend & PostgreSQL
                </h2>
                <p style={{ margin: 0, fontSize: '14px', color: 'var(--color-text-secondary)' }}>
                  Service: {data.service}
                </p>
              </div>
            </div>
            <span
              style={{
                padding: '4px 12px',
                borderRadius: '999px',
                fontSize: '13px',
                fontWeight: 600,
                backgroundColor: '#DCFCE7',
                color: '#16A34A',
              }}
            >
              {data.status.toUpperCase()}
            </span>
          </div>
        )}
      </section>
    </div>
  );
}
