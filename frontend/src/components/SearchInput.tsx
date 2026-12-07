import { Search, X } from 'lucide-react';

interface SearchInputProps {
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  ariaLabel?: string;
  minWidth?: string;
  maxWidth?: string;
}

export function SearchInput({
  value,
  onChange,
  placeholder,
  ariaLabel,
  minWidth = '220px',
  maxWidth = '320px',
}: SearchInputProps) {
  return (
    <div style={{ position: 'relative', flex: `1 1 ${minWidth}`, maxWidth }}>
      <Search
        size={16}
        color="#64748B"
        style={{
          position: 'absolute',
          left: '12px',
          top: '50%',
          transform: 'translateY(-50%)',
          pointerEvents: 'none',
        }}
      />
      <input
        type="text"
        className="input"
        aria-label={ariaLabel ?? placeholder}
        style={{ paddingLeft: '36px', paddingRight: value ? '32px' : '12px' }}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      {value && (
        <button
          type="button"
          aria-label="Hapus pencarian"
          onClick={() => onChange('')}
          style={{
            position: 'absolute',
            right: '8px',
            top: '50%',
            transform: 'translateY(-50%)',
            background: 'transparent',
            border: 'none',
            padding: '2px',
            cursor: 'pointer',
            color: '#64748B',
            display: 'inline-flex',
            alignItems: 'center',
          }}
        >
          <X size={14} />
        </button>
      )}
    </div>
  );
}
