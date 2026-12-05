package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type nilaiRepo struct {
	db *sql.DB
}

func NewNilaiRepository(db *sql.DB) domain.NilaiRepository {
	return &nilaiRepo{db: db}
}

func (r *nilaiRepo) RunInTx(ctx context.Context, fn func(txRepo domain.NilaiTxRepository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("nilaiRepo.RunInTx begin: %w", err)
	}
	defer tx.Rollback()

	if err := fn(&nilaiTxRepo{tx: tx}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("nilaiRepo.RunInTx commit: %w", err)
	}
	return nil
}

func (r *nilaiRepo) GetKrsBlokBasic(ctx context.Context, krsBlokID uuid.UUID) (*domain.KrsBlok, error) {
	const query = `
		SELECT id, mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke,
		       nilai_akhir, nilai_huruf, status, is_locked, version, created_at, updated_at
		FROM krs_blok
		WHERE id = $1
	`
	var k domain.KrsBlok
	err := r.db.QueryRowContext(ctx, query, krsBlokID).Scan(
		&k.ID, &k.MahasiswaID, &k.BlokID, &k.TahunAkademikID, &k.SemesterAmbil, &k.AttemptKe,
		&k.NilaiAkhir, &k.NilaiHuruf, &k.Status, &k.IsLocked, &k.Version, &k.CreatedAt, &k.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("nilaiRepo.GetKrsBlokBasic: data KRS tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetKrsBlokBasic: %w", err)
	}
	return &k, nil
}

func (r *nilaiRepo) GetPesertaByBlokAndTA(ctx context.Context, blokID, tahunAkademikID uuid.UUID) ([]domain.PesertaBlokRow, error) {
	const krsQuery = `
		SELECT
			k.id, k.mahasiswa_id, m.nim, m.nama,
			k.attempt_ke, k.semester_ambil, k.nilai_akhir, k.nilai_huruf,
			k.status, k.is_locked, k.version
		FROM krs_blok k
		JOIN mahasiswa m ON m.id = k.mahasiswa_id
		WHERE k.blok_id = $1 AND k.tahun_akademik_id = $2
		ORDER BY m.nim ASC, k.attempt_ke DESC
	`
	rows, err := r.db.QueryContext(ctx, krsQuery, blokID, tahunAkademikID)
	if err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA krs: %w", err)
	}
	defer rows.Close()

	peserta := make([]domain.PesertaBlokRow, 0)
	krsIndex := make(map[uuid.UUID]int)
	krsIDs := make([]uuid.UUID, 0)

	for rows.Next() {
		var p domain.PesertaBlokRow
		if err := rows.Scan(
			&p.KrsBlokID, &p.MahasiswaID, &p.NIM, &p.Nama,
			&p.AttemptKe, &p.SemesterAmbil, &p.NilaiAkhir, &p.NilaiHuruf,
			&p.Status, &p.IsLocked, &p.KrsVersion,
		); err != nil {
			return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA scan: %w", err)
		}
		p.KomponenNilai = make([]domain.KomponenNilaiDetail, 0)
		krsIndex[p.KrsBlokID] = len(peserta)
		krsIDs = append(krsIDs, p.KrsBlokID)
		peserta = append(peserta, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA rows: %w", err)
	}
	if len(peserta) == 0 {
		return peserta, nil
	}

	// Load block components
	kompRows, err := r.db.QueryContext(ctx, `
		SELECT id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib
		FROM blok_komponen
		WHERE blok_id = $1
		ORDER BY nama_komponen ASC
	`, blokID)
	if err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA komponen: %w", err)
	}
	defer kompRows.Close()

	kompTemplates := make([]domain.KomponenNilaiDetail, 0)
	for kompRows.Next() {
		var kd domain.KomponenNilaiDetail
		if err := kompRows.Scan(&kd.BlokKomponenID, &kd.NamaKomponen, &kd.Bobot, &kd.NilaiMinimalLulus, &kd.IsWajib); err != nil {
			return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA komponen scan: %w", err)
		}
		kompTemplates = append(kompTemplates, kd)
	}
	if err := kompRows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA komponen rows: %w", err)
	}

	// Load existing nilai_komponen for these krs_blok IDs
	nkRows, err := r.db.QueryContext(ctx, `
		SELECT id, krs_blok_id, blok_komponen_id, nilai_awal, nilai_remedial, nilai_efektif, version
		FROM nilai_komponen
		WHERE krs_blok_id = ANY($1)
	`, krsIDs)
	if err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA nilai: %w", err)
	}
	defer nkRows.Close()

	type nkKey struct {
		krsID  uuid.UUID
		kompID uuid.UUID
	}
	nkMap := make(map[nkKey]domain.NilaiKomponen)
	for nkRows.Next() {
		var nk domain.NilaiKomponen
		if err := nkRows.Scan(&nk.ID, &nk.KrsBlokID, &nk.BlokKomponenID, &nk.NilaiAwal, &nk.NilaiRemedial, &nk.NilaiEfektif, &nk.Version); err != nil {
			return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA nilai scan: %w", err)
		}
		nkMap[nkKey{krsID: nk.KrsBlokID, kompID: nk.BlokKomponenID}] = nk
	}
	if err := nkRows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiRepo.GetPesertaByBlokAndTA nilai rows: %w", err)
	}

	for i := range peserta {
		for _, tmpl := range kompTemplates {
			detail := tmpl
			if nk, ok := nkMap[nkKey{krsID: peserta[i].KrsBlokID, kompID: tmpl.BlokKomponenID}]; ok {
				nkID := nk.ID
				detail.NilaiKomponenID = &nkID
				detail.NilaiAwal = nk.NilaiAwal
				detail.NilaiRemedial = nk.NilaiRemedial
				detail.NilaiEfektif = nk.NilaiEfektif
				detail.Version = nk.Version
			}
			peserta[i].KomponenNilai = append(peserta[i].KomponenNilai, detail)
		}
	}

	return peserta, nil
}

func (r *nilaiRepo) ListAuditLogsByKrsBlok(ctx context.Context, krsBlokID uuid.UUID) ([]domain.AuditLogDetail, error) {
	const query = `
		SELECT
			a.id, a.nilai_komponen_id, bk.nama_komponen,
			a.diubah_oleh, u.email, a.jenis_perubahan,
			a.nilai_lama, a.nilai_baru, a.alasan, a.created_at
		FROM audit_log_nilai a
		JOIN nilai_komponen nk ON nk.id = a.nilai_komponen_id
		JOIN blok_komponen bk ON bk.id = nk.blok_komponen_id
		JOIN users u ON u.id = a.diubah_oleh
		WHERE nk.krs_blok_id = $1
		ORDER BY a.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, krsBlokID)
	if err != nil {
		return nil, fmt.Errorf("nilaiRepo.ListAuditLogsByKrsBlok query: %w", err)
	}
	defer rows.Close()

	logs := make([]domain.AuditLogDetail, 0)
	for rows.Next() {
		var item domain.AuditLogDetail
		if err := rows.Scan(
			&item.ID, &item.NilaiKomponenID, &item.NamaKomponen,
			&item.DiubahOleh, &item.DiubahOlehEmail, &item.JenisPerubahan,
			&item.NilaiLama, &item.NilaiBaru, &item.Alasan, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("nilaiRepo.ListAuditLogsByKrsBlok scan: %w", err)
		}
		logs = append(logs, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiRepo.ListAuditLogsByKrsBlok rows: %w", err)
	}
	return logs, nil
}

type nilaiTxRepo struct {
	tx *sql.Tx
}

func (r *nilaiTxRepo) GetKrsBlokForUpdate(ctx context.Context, krsBlokID uuid.UUID) (*domain.KrsBlok, error) {
	const query = `
		SELECT id, mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke,
		       nilai_akhir, nilai_huruf, status, is_locked, version, created_at, updated_at
		FROM krs_blok
		WHERE id = $1
		FOR UPDATE
	`
	var k domain.KrsBlok
	err := r.tx.QueryRowContext(ctx, query, krsBlokID).Scan(
		&k.ID, &k.MahasiswaID, &k.BlokID, &k.TahunAkademikID, &k.SemesterAmbil, &k.AttemptKe,
		&k.NilaiAkhir, &k.NilaiHuruf, &k.Status, &k.IsLocked, &k.Version, &k.CreatedAt, &k.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("nilaiTxRepo.GetKrsBlokForUpdate: data KRS tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.GetKrsBlokForUpdate: %w", err)
	}
	return &k, nil
}

func (r *nilaiTxRepo) GetBlokKomponenList(ctx context.Context, blokID uuid.UUID) ([]domain.BlokKomponen, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, blok_id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib, created_at
		FROM blok_komponen
		WHERE blok_id = $1
		ORDER BY nama_komponen ASC
	`, blokID)
	if err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.GetBlokKomponenList: %w", err)
	}
	defer rows.Close()

	list := make([]domain.BlokKomponen, 0)
	for rows.Next() {
		var bk domain.BlokKomponen
		if err := rows.Scan(&bk.ID, &bk.BlokID, &bk.NamaKomponen, &bk.Bobot, &bk.NilaiMinimalLulus, &bk.IsWajib, &bk.CreatedAt); err != nil {
			return nil, fmt.Errorf("nilaiTxRepo.GetBlokKomponenList scan: %w", err)
		}
		list = append(list, bk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.GetBlokKomponenList rows: %w", err)
	}
	return list, nil
}

func (r *nilaiTxRepo) GetNilaiKomponenMap(ctx context.Context, krsBlokID uuid.UUID) (map[uuid.UUID]domain.NilaiKomponen, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, krs_blok_id, blok_komponen_id, nilai_awal, nilai_remedial, nilai_efektif, version, created_at, updated_at
		FROM nilai_komponen
		WHERE krs_blok_id = $1
		FOR UPDATE
	`, krsBlokID)
	if err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.GetNilaiKomponenMap: %w", err)
	}
	defer rows.Close()

	result := make(map[uuid.UUID]domain.NilaiKomponen)
	for rows.Next() {
		var nk domain.NilaiKomponen
		if err := rows.Scan(&nk.ID, &nk.KrsBlokID, &nk.BlokKomponenID, &nk.NilaiAwal, &nk.NilaiRemedial, &nk.NilaiEfektif, &nk.Version, &nk.CreatedAt, &nk.UpdatedAt); err != nil {
			return nil, fmt.Errorf("nilaiTxRepo.GetNilaiKomponenMap scan: %w", err)
		}
		result[nk.BlokKomponenID] = nk
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.GetNilaiKomponenMap rows: %w", err)
	}
	return result, nil
}

func (r *nilaiTxRepo) InsertNilaiKomponen(ctx context.Context, nk domain.NilaiKomponen) (*domain.NilaiKomponen, error) {
	const query = `
		INSERT INTO nilai_komponen (krs_blok_id, blok_komponen_id, nilai_awal, nilai_remedial, nilai_efektif, version)
		VALUES ($1, $2, $3, $4, $5, 1)
		RETURNING id, krs_blok_id, blok_komponen_id, nilai_awal, nilai_remedial, nilai_efektif, version, created_at, updated_at
	`
	var out domain.NilaiKomponen
	err := r.tx.QueryRowContext(ctx, query, nk.KrsBlokID, nk.BlokKomponenID, nk.NilaiAwal, nk.NilaiRemedial, nk.NilaiEfektif).Scan(
		&out.ID, &out.KrsBlokID, &out.BlokKomponenID, &out.NilaiAwal, &out.NilaiRemedial, &out.NilaiEfektif, &out.Version, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError("nilaiTxRepo.InsertNilaiKomponen", err)
	}
	return &out, nil
}

func (r *nilaiTxRepo) UpdateNilaiKomponenWithVersion(ctx context.Context, nk domain.NilaiKomponen, expectedVersion int) (*domain.NilaiKomponen, error) {
	const query = `
		UPDATE nilai_komponen
		SET nilai_awal = $3, nilai_remedial = $4, nilai_efektif = $5, version = version + 1, updated_at = now()
		WHERE id = $1 AND version = $2
		RETURNING id, krs_blok_id, blok_komponen_id, nilai_awal, nilai_remedial, nilai_efektif, version, created_at, updated_at
	`
	var out domain.NilaiKomponen
	err := r.tx.QueryRowContext(ctx, query, nk.ID, expectedVersion, nk.NilaiAwal, nk.NilaiRemedial, nk.NilaiEfektif).Scan(
		&out.ID, &out.KrsBlokID, &out.BlokKomponenID, &out.NilaiAwal, &out.NilaiRemedial, &out.NilaiEfektif, &out.Version, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("konflik optimistic locking pada nilai komponen (silakan muat ulang data): %w", domain.ErrConflict)
	}
	if err != nil {
		return nil, mapPGError("nilaiTxRepo.UpdateNilaiKomponenWithVersion", err)
	}
	return &out, nil
}

func (r *nilaiTxRepo) InsertAuditLog(ctx context.Context, entry domain.AuditLogNilai) error {
	const query = `
		INSERT INTO audit_log_nilai (nilai_komponen_id, diubah_oleh, jenis_perubahan, nilai_lama, nilai_baru, alasan)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := r.tx.ExecContext(ctx, query, entry.NilaiKomponenID, entry.DiubahOleh, entry.JenisPerubahan, entry.NilaiLama, entry.NilaiBaru, entry.Alasan); err != nil {
		return mapPGError("nilaiTxRepo.InsertAuditLog", err)
	}
	return nil
}

func (r *nilaiTxRepo) ListKonversiNilai(ctx context.Context) ([]domain.KonversiNilai, error) {
	rows, err := r.tx.QueryContext(ctx, `
		SELECT id, nilai_huruf, nilai_minimum, bobot_ipk
		FROM konversi_nilai
		ORDER BY nilai_minimum DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.ListKonversiNilai: %w", err)
	}
	defer rows.Close()

	list := make([]domain.KonversiNilai, 0)
	for rows.Next() {
		var kn domain.KonversiNilai
		if err := rows.Scan(&kn.ID, &kn.NilaiHuruf, &kn.NilaiMinimum, &kn.BobotIPK); err != nil {
			return nil, fmt.Errorf("nilaiTxRepo.ListKonversiNilai scan: %w", err)
		}
		list = append(list, kn)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("nilaiTxRepo.ListKonversiNilai rows: %w", err)
	}
	return list, nil
}

func (r *nilaiTxRepo) UpdateKrsBlokGrading(ctx context.Context, krsBlokID uuid.UUID, nilaiAkhir *float64, nilaiHuruf *string, status domain.StatusKelulusan) (*domain.KrsBlok, error) {
	const query = `
		UPDATE krs_blok
		SET nilai_akhir = $2, nilai_huruf = $3, status = $4, version = version + 1, updated_at = now()
		WHERE id = $1
		RETURNING id, mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke,
		          nilai_akhir, nilai_huruf, status, is_locked, version, created_at, updated_at
	`
	var out domain.KrsBlok
	err := r.tx.QueryRowContext(ctx, query, krsBlokID, nilaiAkhir, nilaiHuruf, status).Scan(
		&out.ID, &out.MahasiswaID, &out.BlokID, &out.TahunAkademikID, &out.SemesterAmbil, &out.AttemptKe,
		&out.NilaiAkhir, &out.NilaiHuruf, &out.Status, &out.IsLocked, &out.Version, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError("nilaiTxRepo.UpdateKrsBlokGrading", err)
	}
	return &out, nil
}

func (r *nilaiTxRepo) LockKrsBlok(ctx context.Context, krsBlokID uuid.UUID, expectedVersion int) (*domain.KrsBlok, error) {
	const query = `
		UPDATE krs_blok
		SET is_locked = true, version = version + 1, updated_at = now()
		WHERE id = $1 AND version = $2
		RETURNING id, mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke,
		          nilai_akhir, nilai_huruf, status, is_locked, version, created_at, updated_at
	`
	var out domain.KrsBlok
	err := r.tx.QueryRowContext(ctx, query, krsBlokID, expectedVersion).Scan(
		&out.ID, &out.MahasiswaID, &out.BlokID, &out.TahunAkademikID, &out.SemesterAmbil, &out.AttemptKe,
		&out.NilaiAkhir, &out.NilaiHuruf, &out.Status, &out.IsLocked, &out.Version, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("konflik optimistic locking saat mengunci nilai blok: %w", domain.ErrConflict)
	}
	if err != nil {
		return nil, mapPGError("nilaiTxRepo.LockKrsBlok", err)
	}
	return &out, nil
}
