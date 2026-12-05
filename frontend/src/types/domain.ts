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

export interface AuthUserProfile {
  id: string;
  email: string;
  role: UserRole;
  mahasiswa_id?: string | null;
  dosen_id?: string | null;
  nama: string;
}

export interface AuthTokenPair {
  access_token: string;
  refresh_token: string;
  expires_in_seconds: number;
  user: AuthUserProfile;
}

export interface LoginPayload {
  email: string;
  password: string;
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

export interface BlokDosenAssignment {
  blok_id: string;
  blok_kode: string;
  blok_nama: string;
  sks: number;
  semester: number;
  dosen_id: string;
  dosen_nama: string;
  tahun_akademik_id: string;
  tahun_akademik_kode: string;
}

export interface AssignBlokDosenPayload {
  dosen_id: string;
  tahun_akademik_id: string;
}

export interface KrsBlokDetail {
  id: string;
  mahasiswa_id: string;
  blok_id: string;
  tahun_akademik_id: string;
  semester_ambil: number;
  attempt_ke: number;
  nilai_akhir?: number | null;
  nilai_huruf?: string | null;
  status: StatusKelulusan;
  is_locked: boolean;
  version: number;
  created_at: string;
  updated_at: string;
  blok_kode: string;
  blok_nama: string;
  sks: number;
  blok_semester: number;
  tahun_akademik_kode: string;
  mahasiswa_nim: string;
  mahasiswa_nama: string;
}

export interface AvailableBlokForKrs extends Blok {
  prasyarat_terpenuhi: boolean;
  prasyarat_kurang: string[];
  sudah_lulus: boolean;
  sedang_diambil: boolean;
  bisa_ambil_ulang: boolean;
  attempt_berikutnya: number;
  bisa_registrasi: boolean;
  alasan_blokir?: string;
}

export interface KrsOverview {
  mahasiswa: Mahasiswa;
  tahun_akademik: TahunAkademik;
  total_sks_diambil: number;
  max_sks: number;
  sisa_sks: number;
  daftar_krs: KrsBlokDetail[];
  blok_tersedia: AvailableBlokForKrs[];
}

export interface RegisterKrsPayload {
  mahasiswa_id?: string;
  blok_id: string;
  tahun_akademik_id: string;
  semester_ambil: number;
}

export type JenisPerubahanNilai =
  | 'INPUT_NILAI'
  | 'UPDATE_NILAI'
  | 'INPUT_REMEDIAL'
  | 'ADMIN_OVERRIDE';

export interface KomponenNilaiDetail {
  blok_komponen_id: string;
  nama_komponen: JenisKomponen;
  bobot: number;
  nilai_minimal_lulus: number;
  is_wajib: boolean;
  nilai_komponen_id?: string | null;
  nilai_awal?: number | null;
  nilai_remedial?: number | null;
  nilai_efektif?: number | null;
  version: number;
}

export interface PesertaBlokRow {
  krs_blok_id: string;
  mahasiswa_id: string;
  nim: string;
  nama: string;
  attempt_ke: number;
  semester_ambil: number;
  nilai_akhir?: number | null;
  nilai_huruf?: string | null;
  status: StatusKelulusan;
  is_locked: boolean;
  krs_version: number;
  komponen_nilai: KomponenNilaiDetail[];
}

export interface PesertaBlokResponse {
  blok: Blok;
  tahun_akademik: TahunAkademik;
  peserta: PesertaBlokRow[];
}

export interface InputNilaiPayload {
  blok_komponen_id: string;
  tipe: 'awal' | 'remedial';
  nilai: number;
  version?: number;
  alasan?: string;
}

export interface AuditLogDetail {
  id: string;
  nilai_komponen_id: string;
  nama_komponen: JenisKomponen;
  diubah_oleh: string;
  diubah_oleh_email: string;
  jenis_perubahan: JenisPerubahanNilai;
  nilai_lama?: number | null;
  nilai_baru: number;
  alasan?: string | null;
  created_at: string;
}

export interface TranskripBlok {
  krs_blok_id: string;
  blok_id: string;
  kode: string;
  nama: string;
  sks: number;
  attempt_ke: number;
  nilai_akhir?: number | null;
  nilai_huruf?: string | null;
  bobot_ipk?: number | null;
  status: StatusKelulusan;
  is_locked: boolean;
  komponen: KomponenNilaiDetail[];
}

export interface TranskripSemester {
  tahun_akademik_id: string;
  tahun_akademik_kode: string;
  semester_ambil: number;
  ips: number;
  total_sks: number;
  blok_list: TranskripBlok[];
}

export interface TranskripResponse {
  mahasiswa: Mahasiswa;
  ipk: number;
  total_sks_lulus: number;
  total_sks_kumulatif: number;
  semester_list: TranskripSemester[];
}

export interface RumahSakit {
  id: string;
  kode: string;
  nama: string;
  kota: string;
}

export interface DepartemenKlinik {
  id: string;
  kode: string;
  nama: string;
  durasi_minggu: number;
  wajib: boolean;
}

export interface PeriodeRotasi {
  id: string;
  nama_periode: string;
  tanggal_mulai: string;
  tanggal_selesai: string;
}

export interface KapasitasRotasiDetail {
  id: string;
  departemen_id: string;
  departemen_kode: string;
  departemen_nama: string;
  rumah_sakit_id: string;
  rumah_sakit_kode: string;
  rumah_sakit_nama: string;
  periode_id: string;
  periode_nama: string;
  kuota: number;
}

export interface KoasMasterResponse {
  rumah_sakit: RumahSakit[];
  departemen: DepartemenKlinik[];
  periode: PeriodeRotasi[];
  kapasitas: KapasitasRotasiDetail[];
}

export interface JadwalRotasiKoasDetail {
  id: string;
  mahasiswa_id: string;
  mahasiswa_nim: string;
  mahasiswa_nama: string;
  angkatan: number;
  departemen_id: string;
  departemen_kode: string;
  departemen_nama: string;
  rumah_sakit_id: string;
  rumah_sakit_kode: string;
  rumah_sakit_nama: string;
  periode_id: string;
  periode_nama: string;
  tanggal_mulai: string;
  tanggal_selesai: string;
  created_at: string;
}

export interface GenerateKoasPayload {
  angkatan: number;
  periode_ids: string[];
}

export interface GenerateKoasResponse {
  angkatan: number;
  jumlah_mahasiswa: number;
  jumlah_jadwal: number;
  jadwal: JadwalRotasiKoasDetail[];
}
