import type { Mahasiswa } from '../types/domain';
import { SearchInput } from './SearchInput';

interface MahasiswaSelectorProps {
  search: string;
  onSearchChange: (value: string) => void;
  items: Mahasiswa[];
  selectedId: string | undefined;
  onSelect: (id: string) => void;
  isLoading: boolean;
  showStatus?: boolean;
}

export function MahasiswaSelector({
  search,
  onSearchChange,
  items,
  selectedId,
  onSelect,
  isLoading,
  showStatus = false,
}: MahasiswaSelectorProps) {
  return (
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px', alignItems: 'flex-end' }}>
      <div style={{ minWidth: '220px', flex: '1 1 220px' }}>
        <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
          Cari Mahasiswa
        </label>
        <SearchInput
          value={search}
          onChange={onSearchChange}
          placeholder="Cari NIM, nama, atau email..."
          minWidth="200px"
          maxWidth="280px"
        />
      </div>

      <div style={{ minWidth: '250px', flex: '1 1 260px' }}>
        <label style={{ display: 'block', fontSize: '12px', fontWeight: 600, marginBottom: '4px' }}>
          Pilih Mahasiswa {isLoading ? '(Memuat...)' : ''}
        </label>
        <select
          className="select"
          value={selectedId ?? ''}
          disabled={isLoading || items.length === 0}
          onChange={(e) => onSelect(e.target.value)}
        >
          {items.length === 0 ? (
            <option value="">
              {isLoading ? 'Memuat daftar mahasiswa...' : 'Tidak ada mahasiswa cocok'}
            </option>
          ) : (
            items.map((m) => (
              <option key={m.id} value={m.id}>
                {m.nim} — {m.nama}
                {showStatus ? ` (${m.status})` : ''}
              </option>
            ))
          )}
        </select>
      </div>
    </div>
  );
}
