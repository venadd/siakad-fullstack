package utils

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"

	"github.com/go-pdf/fpdf"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

func ExportTranskripCSV(t domain.TranskripResponse) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	headers := []string{
		"NIM", "Nama", "Tahun Akademik", "Semester Ambil",
		"Kode Blok", "Nama Blok", "SKS", "Attempt",
		"Nilai Akhir", "Nilai Huruf", "Bobot IPK", "Status",
	}
	if err := w.Write(headers); err != nil {
		return nil, fmt.Errorf("ExportTranskripCSV header: %w", err)
	}

	for _, sem := range t.SemesterList {
		for _, b := range sem.BlokList {
			nilaiAkhir := "-"
			if b.NilaiAkhir != nil {
				nilaiAkhir = fmt.Sprintf("%.2f", *b.NilaiAkhir)
			}
			nilaiHuruf := "-"
			if b.NilaiHuruf != nil {
				nilaiHuruf = *b.NilaiHuruf
			}
			bobotIPK := "-"
			if b.BobotIPK != nil {
				bobotIPK = fmt.Sprintf("%.2f", *b.BobotIPK)
			}

			row := []string{
				t.Mahasiswa.NIM,
				t.Mahasiswa.Nama,
				sem.TahunAkademikKode,
				strconv.Itoa(sem.SemesterAmbil),
				b.Kode,
				b.Nama,
				strconv.Itoa(b.SKS),
				strconv.Itoa(b.AttemptKe),
				nilaiAkhir,
				nilaiHuruf,
				bobotIPK,
				string(b.Status),
			}
			if err := w.Write(row); err != nil {
				return nil, fmt.Errorf("ExportTranskripCSV row: %w", err)
			}
		}
	}

	if err := w.Write([]string{}); err != nil {
		return nil, fmt.Errorf("ExportTranskripCSV spacer: %w", err)
	}
	if err := w.Write([]string{"IPK Kumulatif", fmt.Sprintf("%.2f", t.IPK), "Total SKS Lulus", strconv.Itoa(t.TotalSksLulus)}); err != nil {
		return nil, fmt.Errorf("ExportTranskripCSV summary: %w", err)
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("ExportTranskripCSV flush: %w", err)
	}
	return buf.Bytes(), nil
}

func ExportTranskripPDF(t domain.TranskripResponse) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 15)
	pdf.CellFormat(0, 8, "TRANSKRIP AKADEMIK PROGRAM STUDI KEDOKTERAN", "", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(0, 6, fmt.Sprintf("NIM: %s   |   Nama: %s   |   Angkatan: %d   |   Status: %s",
		t.Mahasiswa.NIM, t.Mahasiswa.Nama, t.Mahasiswa.Angkatan, t.Mahasiswa.Status), "", 1, "C", false, 0, "")
	pdf.Ln(4)

	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 7, fmt.Sprintf("IPK Kumulatif: %.2f   |   Total SKS Lulus: %d   |   Total SKS Diambil (Unik): %d",
		t.IPK, t.TotalSksLulus, t.TotalSksKumulatif), "", 1, "L", false, 0, "")
	pdf.Ln(3)

	for _, sem := range t.SemesterList {
		pdf.SetFont("Arial", "B", 10)
		pdf.SetFillColor(234, 241, 250)
		pdf.CellFormat(0, 7, fmt.Sprintf("Semester %d (%s)  -  IPS: %.2f  (%d SKS)",
			sem.SemesterAmbil, sem.TahunAkademikKode, sem.IPS, sem.TotalSks), "1", 1, "L", true, 0, "")

		pdf.SetFont("Arial", "B", 9)
		pdf.CellFormat(24, 6, "Kode", "1", 0, "L", false, 0, "")
		pdf.CellFormat(78, 6, "Nama Blok", "1", 0, "L", false, 0, "")
		pdf.CellFormat(12, 6, "SKS", "1", 0, "C", false, 0, "")
		pdf.CellFormat(14, 6, "Ke-", "1", 0, "C", false, 0, "")
		pdf.CellFormat(20, 6, "Nilai", "1", 0, "R", false, 0, "")
		pdf.CellFormat(14, 6, "Huruf", "1", 0, "C", false, 0, "")
		pdf.CellFormat(20, 6, "Status", "1", 1, "C", false, 0, "")

		pdf.SetFont("Arial", "", 9)
		for _, b := range sem.BlokList {
			nilai := "-"
			if b.NilaiAkhir != nil {
				nilai = fmt.Sprintf("%.2f", *b.NilaiAkhir)
			}
			huruf := "-"
			if b.NilaiHuruf != nil {
				huruf = *b.NilaiHuruf
			}
			nama := b.Nama
			if len(nama) > 38 {
				nama = nama[:35] + "..."
			}
			pdf.CellFormat(24, 6, b.Kode, "1", 0, "L", false, 0, "")
			pdf.CellFormat(78, 6, nama, "1", 0, "L", false, 0, "")
			pdf.CellFormat(12, 6, strconv.Itoa(b.SKS), "1", 0, "C", false, 0, "")
			pdf.CellFormat(14, 6, strconv.Itoa(b.AttemptKe), "1", 0, "C", false, 0, "")
			pdf.CellFormat(20, 6, nilai, "1", 0, "R", false, 0, "")
			pdf.CellFormat(14, 6, huruf, "1", 0, "C", false, 0, "")
			pdf.CellFormat(20, 6, string(b.Status), "1", 1, "C", false, 0, "")
		}
		pdf.Ln(3)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("ExportTranskripPDF output: %w", err)
	}
	return buf.Bytes(), nil
}
