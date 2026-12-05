package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type koasRepo struct {
	db *sql.DB
}

func NewKoasRepository(db *sql.DB) domain.KoasRepository {
	return &koasRepo{db: db}
}

func (r *koasRepo) RunInTx(ctx context.Context, fn func(txRepo domain.KoasTxRepository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("koasRepo.RunInTx begin: %w", err)
	}
	defer tx.Rollback()

	if err := fn(&koasTxRepo{tx: tx}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("koasRepo.RunInTx commit: %w", err)
	}
	return nil
}

func (r *koasRepo) GetMasterData(ctx context.Context) (*domain.KoasMasterResponse, error) {
	rs, err := r.ListRumahSakit(ctx)
	if err != nil {
		return nil, err
	}
	dept, err := r.ListDepartemen(ctx)
	if err != nil {
		return nil, err
	}
	periode, err := r.ListPeriode(ctx)
	if err != nil {
		return nil, err
	}
	kapasitas, err := r.ListKapasitas(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.KoasMasterResponse{
		RumahSakit: rs,
		Departemen: dept,
		Periode:    periode,
		Kapasitas:  kapasitas,
	}, nil
}

// --- Rumah Sakit ---

func (r *koasRepo) ListRumahSakit(ctx context.Context) ([]domain.RumahSakit, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, kode, nama, kota FROM rumah_sakit ORDER BY kode ASC`)
	if err != nil {
		return nil, fmt.Errorf("koasRepo.ListRumahSakit: %w", err)
	}
	defer rows.Close()

	list := make([]domain.RumahSakit, 0)
	for rows.Next() {
		var rs domain.RumahSakit
		if err := rows.Scan(&rs.ID, &rs.Kode, &rs.Nama, &rs.Kota); err != nil {
			return nil, fmt.Errorf("koasRepo.ListRumahSakit scan: %w", err)
		}
		list = append(list, rs)
	}
	return list, rows.Err()
}

func (r *koasRepo) CreateRumahSakit(ctx context.Context, input domain.UpsertRumahSakitInput) (*domain.RumahSakit, error) {
	var rs domain.RumahSakit
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO rumah_sakit (kode, nama, kota) VALUES ($1, $2, $3)
		RETURNING id, kode, nama, kota
	`, input.Kode, input.Nama, input.Kota).Scan(&rs.ID, &rs.Kode, &rs.Nama, &rs.Kota)
	if err != nil {
		return nil, mapPGError("koasRepo.CreateRumahSakit", err)
	}
	return &rs, nil
}

func (r *koasRepo) UpdateRumahSakit(ctx context.Context, id uuid.UUID, input domain.UpsertRumahSakitInput) (*domain.RumahSakit, error) {
	var rs domain.RumahSakit
	err := r.db.QueryRowContext(ctx, `
		UPDATE rumah_sakit SET kode = $2, nama = $3, kota = $4 WHERE id = $1
		RETURNING id, kode, nama, kota
	`, id, input.Kode, input.Nama, input.Kota).Scan(&rs.ID, &rs.Kode, &rs.Nama, &rs.Kota)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("rumah sakit tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, mapPGError("koasRepo.UpdateRumahSakit", err)
	}
	return &rs, nil
}

func (r *koasRepo) DeleteRumahSakit(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM rumah_sakit WHERE id = $1`, id)
	if err != nil {
		return mapPGError("koasRepo.DeleteRumahSakit", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("koasRepo.DeleteRumahSakit rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("rumah sakit tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}

// --- Departemen Klinik ---

func (r *koasRepo) ListDepartemen(ctx context.Context) ([]domain.DepartemenKlinik, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, kode, nama, durasi_minggu, wajib FROM departemen_klinik ORDER BY kode ASC`)
	if err != nil {
		return nil, fmt.Errorf("koasRepo.ListDepartemen: %w", err)
	}
	defer rows.Close()

	list := make([]domain.DepartemenKlinik, 0)
	for rows.Next() {
		var d domain.DepartemenKlinik
		if err := rows.Scan(&d.ID, &d.Kode, &d.Nama, &d.DurasiMinggu, &d.Wajib); err != nil {
			return nil, fmt.Errorf("koasRepo.ListDepartemen scan: %w", err)
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *koasRepo) CreateDepartemen(ctx context.Context, input domain.UpsertDepartemenKlinikInput) (*domain.DepartemenKlinik, error) {
	var d domain.DepartemenKlinik
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO departemen_klinik (kode, nama, durasi_minggu, wajib) VALUES ($1, $2, $3, $4)
		RETURNING id, kode, nama, durasi_minggu, wajib
	`, input.Kode, input.Nama, input.DurasiMinggu, input.Wajib).Scan(&d.ID, &d.Kode, &d.Nama, &d.DurasiMinggu, &d.Wajib)
	if err != nil {
		return nil, mapPGError("koasRepo.CreateDepartemen", err)
	}
	return &d, nil
}

func (r *koasRepo) UpdateDepartemen(ctx context.Context, id uuid.UUID, input domain.UpsertDepartemenKlinikInput) (*domain.DepartemenKlinik, error) {
	var d domain.DepartemenKlinik
	err := r.db.QueryRowContext(ctx, `
		UPDATE departemen_klinik SET kode = $2, nama = $3, durasi_minggu = $4, wajib = $5 WHERE id = $1
		RETURNING id, kode, nama, durasi_minggu, wajib
	`, id, input.Kode, input.Nama, input.DurasiMinggu, input.Wajib).Scan(&d.ID, &d.Kode, &d.Nama, &d.DurasiMinggu, &d.Wajib)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("departemen klinik tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, mapPGError("koasRepo.UpdateDepartemen", err)
	}
	return &d, nil
}

func (r *koasRepo) DeleteDepartemen(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM departemen_klinik WHERE id = $1`, id)
	if err != nil {
		return mapPGError("koasRepo.DeleteDepartemen", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("koasRepo.DeleteDepartemen rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("departemen klinik tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}

// --- Periode Rotasi ---

func (r *koasRepo) ListPeriode(ctx context.Context) ([]domain.PeriodeRotasi, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, nama_periode, tanggal_mulai, tanggal_selesai
		FROM periode_rotasi
		ORDER BY tanggal_mulai ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("koasRepo.ListPeriode: %w", err)
	}
	defer rows.Close()

	list := make([]domain.PeriodeRotasi, 0)
	for rows.Next() {
		var p domain.PeriodeRotasi
		if err := rows.Scan(&p.ID, &p.NamaPeriode, &p.TanggalMulai, &p.TanggalSelesai); err != nil {
			return nil, fmt.Errorf("koasRepo.ListPeriode scan: %w", err)
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *koasRepo) CreatePeriode(ctx context.Context, p domain.PeriodeRotasi) (*domain.PeriodeRotasi, error) {
	var out domain.PeriodeRotasi
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO periode_rotasi (nama_periode, tanggal_mulai, tanggal_selesai)
		VALUES ($1, $2, $3)
		RETURNING id, nama_periode, tanggal_mulai, tanggal_selesai
	`, p.NamaPeriode, p.TanggalMulai, p.TanggalSelesai).Scan(&out.ID, &out.NamaPeriode, &out.TanggalMulai, &out.TanggalSelesai)
	if err != nil {
		return nil, mapPGError("koasRepo.CreatePeriode", err)
	}
	return &out, nil
}

func (r *koasRepo) UpdatePeriode(ctx context.Context, id uuid.UUID, p domain.PeriodeRotasi) (*domain.PeriodeRotasi, error) {
	var out domain.PeriodeRotasi
	err := r.db.QueryRowContext(ctx, `
		UPDATE periode_rotasi SET nama_periode = $2, tanggal_mulai = $3, tanggal_selesai = $4 WHERE id = $1
		RETURNING id, nama_periode, tanggal_mulai, tanggal_selesai
	`, id, p.NamaPeriode, p.TanggalMulai, p.TanggalSelesai).Scan(&out.ID, &out.NamaPeriode, &out.TanggalMulai, &out.TanggalSelesai)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("periode rotasi tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, mapPGError("koasRepo.UpdatePeriode", err)
	}
	return &out, nil
}

func (r *koasRepo) DeletePeriode(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM periode_rotasi WHERE id = $1`, id)
	if err != nil {
		return mapPGError("koasRepo.DeletePeriode", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("koasRepo.DeletePeriode rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("periode rotasi tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}

// --- Kapasitas Rotasi ---

func (r *koasRepo) ListKapasitas(ctx context.Context) ([]domain.KapasitasRotasiDetail, error) {
	const query = `
		SELECT
			k.id, k.departemen_id, d.kode, d.nama,
			k.rumah_sakit_id, rs.kode, rs.nama,
			k.periode_id, p.nama_periode, k.kuota
		FROM kapasitas_rotasi k
		JOIN departemen_klinik d ON d.id = k.departemen_id
		JOIN rumah_sakit rs ON rs.id = k.rumah_sakit_id
		JOIN periode_rotasi p ON p.id = k.periode_id
		ORDER BY p.tanggal_mulai ASC, d.kode ASC, rs.kode ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("koasRepo.ListKapasitas: %w", err)
	}
	defer rows.Close()

	list := make([]domain.KapasitasRotasiDetail, 0)
	for rows.Next() {
		var item domain.KapasitasRotasiDetail
		if err := rows.Scan(
			&item.ID, &item.DepartemenID, &item.DepartemenKode, &item.DepartemenNama,
			&item.RumahSakitID, &item.RumahSakitKode, &item.RumahSakitNama,
			&item.PeriodeID, &item.PeriodeNama, &item.Kuota,
		); err != nil {
			return nil, fmt.Errorf("koasRepo.ListKapasitas scan: %w", err)
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *koasRepo) UpsertKapasitas(ctx context.Context, input domain.UpsertKapasitasRotasiInput) (*domain.KapasitasRotasi, error) {
	const query = `
		INSERT INTO kapasitas_rotasi (departemen_id, rumah_sakit_id, periode_id, kuota)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (departemen_id, rumah_sakit_id, periode_id) DO UPDATE SET
			kuota = EXCLUDED.kuota
		RETURNING id, departemen_id, rumah_sakit_id, periode_id, kuota
	`
	var out domain.KapasitasRotasi
	err := r.db.QueryRowContext(ctx, query, input.DepartemenID, input.RumahSakitID, input.PeriodeID, input.Kuota).Scan(
		&out.ID, &out.DepartemenID, &out.RumahSakitID, &out.PeriodeID, &out.Kuota,
	)
	if err != nil {
		return nil, mapPGError("koasRepo.UpsertKapasitas", err)
	}
	return &out, nil
}

func (r *koasRepo) DeleteKapasitas(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM kapasitas_rotasi WHERE id = $1`, id)
	if err != nil {
		return mapPGError("koasRepo.DeleteKapasitas", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("koasRepo.DeleteKapasitas rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("kapasitas rotasi tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}

// --- Jadwal Query ---

func (r *koasRepo) ListJadwal(ctx context.Context, filter domain.KoasJadwalFilter) ([]domain.JadwalRotasiKoasDetail, error) {
	conditions := make([]string, 0, 4)
	args := make([]any, 0, 4)
	idx := 1

	if filter.Angkatan != nil {
		conditions = append(conditions, fmt.Sprintf("m.angkatan = $%d", idx))
		args = append(args, *filter.Angkatan)
		idx++
	}
	if filter.MahasiswaID != nil {
		conditions = append(conditions, fmt.Sprintf("j.mahasiswa_id = $%d", idx))
		args = append(args, *filter.MahasiswaID)
		idx++
	}
	if filter.RumahSakitID != nil {
		conditions = append(conditions, fmt.Sprintf("j.rumah_sakit_id = $%d", idx))
		args = append(args, *filter.RumahSakitID)
		idx++
	}
	if filter.PeriodeID != nil {
		conditions = append(conditions, fmt.Sprintf("j.periode_id = $%d", idx))
		args = append(args, *filter.PeriodeID)
		idx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT
			j.id, j.mahasiswa_id, m.nim, m.nama, m.angkatan,
			j.departemen_id, d.kode, d.nama,
			j.rumah_sakit_id, rs.kode, rs.nama,
			j.periode_id, p.nama_periode, p.tanggal_mulai, p.tanggal_selesai,
			j.created_at
		FROM jadwal_rotasi_koas j
		JOIN mahasiswa m ON m.id = j.mahasiswa_id
		JOIN departemen_klinik d ON d.id = j.departemen_id
		JOIN rumah_sakit rs ON rs.id = j.rumah_sakit_id
		JOIN periode_rotasi p ON p.id = j.periode_id
		%s
		ORDER BY m.nim ASC, p.tanggal_mulai ASC
	`, whereClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("koasRepo.ListJadwal: %w", err)
	}
	defer rows.Close()

	list := make([]domain.JadwalRotasiKoasDetail, 0)
	for rows.Next() {
		var item domain.JadwalRotasiKoasDetail
		if err := rows.Scan(
			&item.ID, &item.MahasiswaID, &item.MahasiswaNIM, &item.MahasiswaNama, &item.Angkatan,
			&item.DepartemenID, &item.DepartemenKode, &item.DepartemenNama,
			&item.RumahSakitID, &item.RumahSakitKode, &item.RumahSakitNama,
			&item.PeriodeID, &item.PeriodeNama, &item.TanggalMulai, &item.TanggalSelesai,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("koasRepo.ListJadwal scan: %w", err)
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

// --- Transactional Helper for Generator ---

type koasTxRepo struct {
	tx *sql.Tx
}

func (r *koasTxRepo) ListActiveMahasiswaByAngkatan(ctx context.Context, angkatan int) ([]domain.Mahasiswa, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, user_id, nim, nama, email, angkatan, status, created_at, updated_at
		FROM mahasiswa
		WHERE angkatan = $1 AND status = 'aktif'
		ORDER BY nim ASC
		FOR UPDATE
	`, angkatan)
	if err != nil {
		return nil, fmt.Errorf("koasTxRepo.ListActiveMahasiswaByAngkatan: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Mahasiswa, 0)
	for rows.Next() {
		var m domain.Mahasiswa
		if err := rows.Scan(&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Email, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("koasTxRepo.ListActiveMahasiswaByAngkatan scan: %w", err)
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (r *koasTxRepo) ListMandatoryDepartemen(ctx context.Context) ([]domain.DepartemenKlinik, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, kode, nama, durasi_minggu, wajib
		FROM departemen_klinik
		WHERE wajib = true
		ORDER BY kode ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("koasTxRepo.ListMandatoryDepartemen: %w", err)
	}
	defer rows.Close()

	list := make([]domain.DepartemenKlinik, 0)
	for rows.Next() {
		var d domain.DepartemenKlinik
		if err := rows.Scan(&d.ID, &d.Kode, &d.Nama, &d.DurasiMinggu, &d.Wajib); err != nil {
			return nil, fmt.Errorf("koasTxRepo.ListMandatoryDepartemen scan: %w", err)
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *koasTxRepo) ListPeriodeByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.PeriodeRotasi, error) {
	var rows *sql.Rows
	var err error
	if len(ids) == 0 {
		rows, err = r.tx.QueryContext(ctx, `
			SELECT id, nama_periode, tanggal_mulai, tanggal_selesai
			FROM periode_rotasi
			ORDER BY tanggal_mulai ASC
		`)
	} else {
		rows, err = r.tx.QueryContext(ctx, `
			SELECT id, nama_periode, tanggal_mulai, tanggal_selesai
			FROM periode_rotasi
			WHERE id = ANY($1)
			ORDER BY tanggal_mulai ASC
		`, ids)
	}
	if err != nil {
		return nil, fmt.Errorf("koasTxRepo.ListPeriodeByIDs: %w", err)
	}
	defer rows.Close()

	list := make([]domain.PeriodeRotasi, 0)
	for rows.Next() {
		var p domain.PeriodeRotasi
		if err := rows.Scan(&p.ID, &p.NamaPeriode, &p.TanggalMulai, &p.TanggalSelesai); err != nil {
			return nil, fmt.Errorf("koasTxRepo.ListPeriodeByIDs scan: %w", err)
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *koasTxRepo) ListAllRumahSakit(ctx context.Context) ([]domain.RumahSakit, error) {
	rows, err := r.tx.QueryContext(ctx, `SELECT id, kode, nama, kota FROM rumah_sakit ORDER BY kode ASC`)
	if err != nil {
		return nil, fmt.Errorf("koasTxRepo.ListAllRumahSakit: %w", err)
	}
	defer rows.Close()

	list := make([]domain.RumahSakit, 0)
	for rows.Next() {
		var rs domain.RumahSakit
		if err := rows.Scan(&rs.ID, &rs.Kode, &rs.Nama, &rs.Kota); err != nil {
			return nil, fmt.Errorf("koasTxRepo.ListAllRumahSakit scan: %w", err)
		}
		list = append(list, rs)
	}
	return list, rows.Err()
}

func (r *koasTxRepo) ListKapasitasByPeriodes(ctx context.Context, periodeIDs []uuid.UUID) ([]domain.KapasitasRotasi, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, departemen_id, rumah_sakit_id, periode_id, kuota
		FROM kapasitas_rotasi
		WHERE periode_id = ANY($1)
		FOR UPDATE
	`, periodeIDs)
	if err != nil {
		return nil, fmt.Errorf("koasTxRepo.ListKapasitasByPeriodes: %w", err)
	}
	defer rows.Close()

	list := make([]domain.KapasitasRotasi, 0)
	for rows.Next() {
		var k domain.KapasitasRotasi
		if err := rows.Scan(&k.ID, &k.DepartemenID, &k.RumahSakitID, &k.PeriodeID, &k.Kuota); err != nil {
			return nil, fmt.Errorf("koasTxRepo.ListKapasitasByPeriodes scan: %w", err)
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

func (r *koasTxRepo) DeleteJadwalByMahasiswaIDs(ctx context.Context, mahasiswaIDs []uuid.UUID) error {
	if _, err := r.tx.ExecContext(ctx, `DELETE FROM jadwal_rotasi_koas WHERE mahasiswa_id = ANY($1)`, mahasiswaIDs); err != nil {
		return mapPGError("koasTxRepo.DeleteJadwalByMahasiswaIDs", err)
	}
	return nil
}

func (r *koasTxRepo) InsertJadwalBatch(ctx context.Context, entries []domain.JadwalRotasiKoas) error {
	for _, e := range entries {
		if _, err := r.tx.ExecContext(ctx, `
			INSERT INTO jadwal_rotasi_koas (mahasiswa_id, departemen_id, rumah_sakit_id, periode_id)
			VALUES ($1, $2, $3, $4)
		`, e.MahasiswaID, e.DepartemenID, e.RumahSakitID, e.PeriodeID); err != nil {
			return mapPGError("koasTxRepo.InsertJadwalBatch", err)
		}
	}
	return nil
}
