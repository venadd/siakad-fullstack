export type UserRole = 'admin_akademik' | 'dosen' | 'mahasiswa';

export type StatusMahasiswa = 'aktif' | 'cuti' | 'lulus' | 'dropout';

export type JenisKomponen = 'MCQ' | 'PBL' | 'Skills_Lab' | 'OSCE';

export type StatusKelulusan = 'BELUM_DINILAI' | 'LULUS' | 'TIDAK_LULUS';

export interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
}

export interface PaginatedResult<T> {
  items: T[];
  page: number;
  limit: number;
  total_items: number;
  total_pages: number;
}

export interface HealthStatus {
  status: string;
  service: string;
}

export interface Mahasiswa {
  id: string;
  user_id?: string | null;
  nim: string;
  nama: string;
  email: string;
  angkatan: number;
  status: StatusMahasiswa;
  created_at: string;
  updated_at: string;
}

export interface UpsertMahasiswaPayload {
  nim: string;
  nama: string;
  email: string;
  angkatan: number;
  status: StatusMahasiswa;
}

export interface Dosen {
  id: string;
  user_id?: string | null;
  nip: string;
  nama: string;
  email: string;
  created_at: string;
  updated_at: string;
}

export interface UpsertDosenPayload {
  nip: string;
  nama: string;
  email: string;
}

export interface TahunAkademik {
  id: string;
  kode: string;
  tahun_mulai: number;
  tahun_selesai: number;
  semester: number;
  tanggal_mulai: string;
  tanggal_selesai: string;
  is_aktif: boolean;
  created_at: string;
}

export interface BlokKomponen {
  id: string;
  blok_id: string;
  nama_komponen: JenisKomponen;
  bobot: number;
  nilai_minimal_lulus: number;
  is_wajib: boolean;
  created_at: string;
}

export interface BlokSummary {
  id: string;
  kode: string;
  nama: string;
  sks: number;
  semester: number;
}

export interface Blok {
  id: string;
  kode: string;
  nama: string;
  sks: number;
  semester: number;
  komponen: BlokKomponen[];
  prasyarat_ids: string[];
  prasyarat?: BlokSummary[];
  created_at: string;
  updated_at: string;
}

export interface KomponenInput {
  nama_komponen: JenisKomponen;
  bobot: number;
  nilai_minimal_lulus: number;
  is_wajib: boolean;
}

export interface UpsertBlokPayload {
  kode: string;
  nama: string;
  sks: number;
  semester: number;
  prasyarat_ids: string[];
  komponen: KomponenInput[];
}
