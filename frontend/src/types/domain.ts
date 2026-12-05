export type UserRole = 'admin_akademik' | 'dosen' | 'mahasiswa';

export type StatusMahasiswa = 'aktif' | 'cuti' | 'lulus' | 'dropout';

export type JenisKomponen = 'MCQ' | 'PBL' | 'Skills_Lab' | 'OSCE';

export type StatusKelulusan = 'BELUM_DINILAI' | 'LULUS' | 'TIDAK_LULUS';

export interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
}

export interface HealthStatus {
  status: string;
  service: string;
}
