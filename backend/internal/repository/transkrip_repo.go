package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type transkripRepo struct {
	db *sql.DB
}

func NewTranskripRepository(db *sql.DB) domain.TranskripRepository {
	return &transkripRepo{db: db}
}

func (r *transkripRepo) GetTranskripRecords(
	ctx context.Context,
	mahasiswaID uuid.UUID,
) ([]domain.KrsBlokDetail, map[uuid.UUID][]domain.KomponenNilaiDetail, []domain.KonversiNilai, error) {
	const krsQuery = `
		SELECT
			k.id, k.mahasiswa_id, k.blok_id, k.tahun_akademik_id,
			k.semester_ambil, k.attempt_ke, k.nilai_akhir, k.nilai_huruf,
			k.status, k.is_locked, k.version, k.created_at, k.updated_at,
			b.kode, b.nama, b.sks, b.semester,
			ta.kode, m.nim, m.nama
		FROM krs_blok k
		JOIN blok b ON b.id = k.blok_id
		JOIN tahun_akademik ta ON ta.id = k.tahun_akademik_id
		JOIN mahasiswa m ON m.id = k.mahasiswa_id
		WHERE k.mahasiswa_id = $1
		ORDER BY k.semester_ambil ASC, ta.tahun_mulai ASC, ta.semester ASC, b.kode ASC, k.attempt_ke ASC
	`
	rows, err := r.db.QueryContext(ctx, krsQuery, mahasiswaID)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords krs: %w", err)
	}
	defer rows.Close()

	records := make([]domain.KrsBlokDetail, 0)
	krsIDs := make([]uuid.UUID, 0)
	for rows.Next() {
		var d domain.KrsBlokDetail
		if err := rows.Scan(
			&d.ID, &d.MahasiswaID, &d.BlokID, &d.TahunAkademikID,
			&d.SemesterAmbil, &d.AttemptKe, &d.NilaiAkhir, &d.NilaiHuruf,
			&d.Status, &d.IsLocked, &d.Version, &d.CreatedAt, &d.UpdatedAt,
			&d.BlokKode, &d.BlokNama, &d.SKS, &d.BlokSemester,
			&d.TahunAkademikKode, &d.MahasiswaNIM, &d.MahasiswaNama,
		); err != nil {
			return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords scan: %w", err)
		}
		records = append(records, d)
		krsIDs = append(krsIDs, d.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords rows: %w", err)
	}

	kompMap := make(map[uuid.UUID][]domain.KomponenNilaiDetail)
	if len(krsIDs) > 0 {
		const kompQuery = `
			SELECT
				k.id AS krs_blok_id,
				bk.id AS blok_komponen_id,
				bk.nama_komponen, bk.bobot, bk.nilai_minimal_lulus, bk.is_wajib,
				nk.id AS nilai_komponen_id,
				nk.nilai_awal, nk.nilai_remedial, nk.nilai_efektif,
				COALESCE(nk.version, 0)
			FROM krs_blok k
			JOIN blok_komponen bk ON bk.blok_id = k.blok_id
			LEFT JOIN nilai_komponen nk ON nk.krs_blok_id = k.id AND nk.blok_komponen_id = bk.id
			WHERE k.id = ANY($1)
			ORDER BY bk.nama_komponen ASC
		`
		kRows, err := r.db.QueryContext(ctx, kompQuery, krsIDs)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords komponen: %w", err)
		}
		defer kRows.Close()

		for kRows.Next() {
			var krsID uuid.UUID
			var kd domain.KomponenNilaiDetail
			if err := kRows.Scan(
				&krsID, &kd.BlokKomponenID, &kd.NamaKomponen, &kd.Bobot, &kd.NilaiMinimalLulus, &kd.IsWajib,
				&kd.NilaiKomponenID, &kd.NilaiAwal, &kd.NilaiRemedial, &kd.NilaiEfektif, &kd.Version,
			); err != nil {
				return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords komp scan: %w", err)
			}
			kompMap[krsID] = append(kompMap[krsID], kd)
		}
		if err := kRows.Err(); err != nil {
			return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords komp rows: %w", err)
		}
	}

	knRows, err := r.db.QueryContext(ctx, `SELECT id, nilai_huruf, nilai_minimum, bobot_ipk FROM konversi_nilai ORDER BY nilai_minimum DESC`)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords konversi: %w", err)
	}
	defer knRows.Close()

	konversi := make([]domain.KonversiNilai, 0)
	for knRows.Next() {
		var kn domain.KonversiNilai
		if err := knRows.Scan(&kn.ID, &kn.NilaiHuruf, &kn.NilaiMinimum, &kn.BobotIPK); err != nil {
			return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords konversi scan: %w", err)
		}
		konversi = append(konversi, kn)
	}
	if err := knRows.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("transkripRepo.GetTranskripRecords konversi rows: %w", err)
	}

	return records, kompMap, konversi, nil
}
