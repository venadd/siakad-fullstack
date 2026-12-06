package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/venadd/siakad-fullstack/backend/internal/app"
	"github.com/venadd/siakad-fullstack/backend/internal/config"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/repository"
)

type apiResp[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data"`
	Error   string `json:"error"`
}

func doReq(t *testing.T, client *http.Client, method, url, token string, body any) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request %s %s: %v", method, url, err)
	}
	var out bytes.Buffer
	_, _ = out.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	return resp, out.Bytes()
}

func TestIntegration_AuthPaginationKrsGradingTransactions(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping PostgreSQL integration test")
	}

	db, err := repository.NewPostgresDB(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	cfg := &config.Config{
		JWTSecret:       "integration-test-secret-minimum-32-chars",
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		CORSOrigin:      "http://localhost:5173",
	}

	srv := httptest.NewServer(app.NewRouter(db, cfg))
	defer srv.Close()

	client := srv.Client()
	base := srv.URL + "/api/v1"

	// 1. Auth Login + Refresh Rotation + Reuse Rejection + Logout
	resp, raw := doReq(t, client, http.MethodPost, base+"/auth/login", "", domain.LoginInput{
		Email: "admin@fk.dinus.ac.id", Password: "Password123!",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin login expected 200, got %d: %s", resp.StatusCode, string(raw))
	}
	var adminLogin apiResp[domain.AuthTokenPair]
	_ = json.Unmarshal(raw, &adminLogin)
	adminTok := adminLogin.Data.AccessToken
	oldRefresh := adminLogin.Data.RefreshToken

	resp, raw = doReq(t, client, http.MethodPost, base+"/auth/refresh", "", domain.RefreshInput{RefreshToken: oldRefresh})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("refresh expected 200, got %d: %s", resp.StatusCode, string(raw))
	}
	var rotated apiResp[domain.AuthTokenPair]
	_ = json.Unmarshal(raw, &rotated)
	adminTok = rotated.Data.AccessToken

	// Reusing oldRefresh must fail (401)
	resp, _ = doReq(t, client, http.MethodPost, base+"/auth/refresh", "", domain.RefreshInput{RefreshToken: oldRefresh})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reused refresh token expected 401, got %d", resp.StatusCode)
	}

	// 2. Mahasiswa Pagination, Search & Filter
	resp, raw = doReq(t, client, http.MethodGet, base+"/mahasiswa?page=1&limit=2&status=aktif&angkatan=2024&search=Nadia", adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mahasiswa list expected 200, got %d: %s", resp.StatusCode, string(raw))
	}
	var mhsPage apiResp[domain.PaginatedResult[domain.Mahasiswa]]
	_ = json.Unmarshal(raw, &mhsPage)
	if len(mhsPage.Data.Items) != 1 || mhsPage.Data.Items[0].NIM != "A12.2024.00001" {
		t.Fatalf("unexpected mahasiswa search result: %+v", mhsPage.Data)
	}

	// Create temporary test student and clean up afterwards
	resp, raw = doReq(t, client, http.MethodPost, base+"/mahasiswa", adminTok, domain.CreateMahasiswaInput{
		NIM:      "T99.2026.00001",
		Nama:     "Integration Test Student",
		Email:    "integration.student@fk.dinus.ac.id",
		Angkatan: 2026,
		Status:   domain.StatusAktif,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create test student expected 201, got %d: %s", resp.StatusCode, string(raw))
	}
	var createdMhs apiResp[domain.Mahasiswa]
	_ = json.Unmarshal(raw, &createdMhs)
	testMhsID := createdMhs.Data.ID

	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM audit_log_nilai WHERE nilai_komponen_id IN (SELECT nk.id FROM nilai_komponen nk JOIN krs_blok k ON k.id = nk.krs_blok_id WHERE k.mahasiswa_id = $1)`, testMhsID); err != nil {
			t.Errorf("cleanup audit_log_nilai: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM nilai_komponen WHERE krs_blok_id IN (SELECT id FROM krs_blok WHERE mahasiswa_id = $1)`, testMhsID); err != nil {
			t.Errorf("cleanup nilai_komponen: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM krs_blok WHERE mahasiswa_id = $1`, testMhsID); err != nil {
			t.Errorf("cleanup krs_blok: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM mahasiswa WHERE id = $1`, testMhsID); err != nil {
			t.Errorf("cleanup mahasiswa: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM refresh_tokens WHERE user_id = $1`, adminLogin.Data.User.ID); err != nil {
			t.Errorf("cleanup refresh_tokens: %v", err)
		}
	})

	// 3. Transactional KRS Blok & Prerequisite Check
	const blk11ID = "55555555-5555-5555-5555-555555555501"
	const blk21ID = "55555555-5555-5555-5555-555555555503"
	const taAktifID = "44444444-4444-4444-4444-444444444402"

	// Register BLK-2.1 without passing prerequisite BLK-1.1 -> must fail 400
	resp, _ = doReq(t, client, http.MethodPost, base+"/krs", adminTok, map[string]any{
		"mahasiswa_id": testMhsID, "blok_id": blk21ID, "tahun_akademik_id": taAktifID, "semester_ambil": 1,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("registering BLK-2.1 without BLK-1.1 expected 400, got %d", resp.StatusCode)
	}

	// Register BLK-1.1 -> must succeed 201
	resp, raw = doReq(t, client, http.MethodPost, base+"/krs", adminTok, map[string]any{
		"mahasiswa_id": testMhsID, "blok_id": blk11ID, "tahun_akademik_id": taAktifID, "semester_ambil": 1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("registering BLK-1.1 expected 201, got %d: %s", resp.StatusCode, string(raw))
	}
	var krsCreated apiResp[domain.KrsBlok]
	_ = json.Unmarshal(raw, &krsCreated)
	krsID := krsCreated.Data.ID

	// 4. Transactional Grading, Remedial, Lock, Audit Log & Transcript
	resp, raw = doReq(t, client, http.MethodGet, base+"/dosen/blok/"+blk11ID+"/peserta?tahun_akademik_id="+taAktifID, adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get peserta expected 200, got %d", resp.StatusCode)
	}
	var peserta apiResp[domain.PesertaBlokResponse]
	_ = json.Unmarshal(raw, &peserta)

	kompIDs := map[domain.JenisKomponen]string{}
	for _, row := range peserta.Data.Peserta {
		if row.KrsBlokID == krsID {
			for _, k := range row.KomponenNilai {
				kompIDs[k.NamaKomponen] = k.BlokKomponenID.String()
			}
		}
	}

	// Grade MCQ=90, PBL=90, Skills_Lab=90, OSCE=65 -> TIDAK_LULUS
	for _, entry := range []struct {
		k domain.JenisKomponen
		v float64
	}{
		{domain.KomponenMCQ, 90},
		{domain.KomponenPBL, 90},
		{domain.KomponenSkillsLab, 90},
		{domain.KomponenOSCE, 65},
	} {
		resp, raw = doReq(t, client, http.MethodPut, base+"/nilai/"+krsID.String(), adminTok, map[string]any{
			"blok_komponen_id": kompIDs[entry.k], "tipe": "awal", "nilai": entry.v, "version": 0,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("upsert %s expected 200, got %d: %s", entry.k, resp.StatusCode, string(raw))
		}
	}
	var graded apiResp[domain.KrsBlok]
	_ = json.Unmarshal(raw, &graded)
	if graded.Data.Status != domain.KelulusanTidakLulus {
		t.Fatalf("expected TIDAK_LULUS when OSCE=65, got %s", graded.Data.Status)
	}

	// Remedial OSCE = 85 -> capped at 70, status becomes LULUS
	resp, raw = doReq(t, client, http.MethodPost, base+"/nilai/"+krsID.String()+"/remedial", adminTok, map[string]any{
		"blok_komponen_id": kompIDs[domain.KomponenOSCE], "nilai": 85, "version": 1,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("remedial OSCE expected 200, got %d: %s", resp.StatusCode, string(raw))
	}
	_ = json.Unmarshal(raw, &graded)
	if graded.Data.Status != domain.KelulusanLulus {
		t.Fatalf("expected LULUS after remedial OSCE, got %s", graded.Data.Status)
	}

	// Verify audit logs created (5 entries) & transcript IPK = 4.00
	resp, raw = doReq(t, client, http.MethodGet, base+"/nilai/"+krsID.String()+"/audit-logs", adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("audit logs expected 200, got %d", resp.StatusCode)
	}
	var logs apiResp[[]domain.AuditLogDetail]
	_ = json.Unmarshal(raw, &logs)
	if len(logs.Data) != 5 {
		t.Fatalf("expected 5 audit logs, got %d", len(logs.Data))
	}

	resp, raw = doReq(t, client, http.MethodGet, base+"/transkrip/"+testMhsID.String(), adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("transkrip expected 200, got %d", resp.StatusCode)
	}
	var tr apiResp[domain.TranskripResponse]
	_ = json.Unmarshal(raw, &tr)
	if tr.Data.IPK != 4.00 {
		t.Fatalf("expected IPK 4.00, got %.2f", tr.Data.IPK)
	}

	// Logout revokes refresh token
	resp, _ = doReq(t, client, http.MethodPost, base+"/auth/logout", adminTok, domain.RefreshInput{RefreshToken: rotated.Data.RefreshToken})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("logout expected 200, got %d", resp.StatusCode)
	}
}
