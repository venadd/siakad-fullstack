package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/config"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/handler"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/repository"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()
	db, err := repository.NewPostgresDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			log.Printf("error closing database: %v", closeErr)
		}
	}()

	// Repositories
	mahasiswaRepo := repository.NewMahasiswaRepository(db)
	dosenRepo := repository.NewDosenRepository(db)
	tahunAkademikRepo := repository.NewTahunAkademikRepository(db)
	blokRepo := repository.NewBlokRepository(db)
	authRepo := repository.NewAuthRepository(db)
	blokDosenRepo := repository.NewBlokDosenRepository(db)
	krsRepo := repository.NewKrsRepository(db)
	nilaiRepo := repository.NewNilaiRepository(db)
	transkripRepo := repository.NewTranskripRepository(db)
	koasRepo := repository.NewKoasRepository(db)

	// Services
	healthSvc := service.NewHealthService(db)
	mahasiswaSvc := service.NewMahasiswaService(mahasiswaRepo)
	dosenSvc := service.NewDosenService(dosenRepo)
	tahunAkademikSvc := service.NewTahunAkademikService(tahunAkademikRepo)
	blokSvc := service.NewBlokService(blokRepo)
	authSvc := service.NewAuthService(authRepo, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	blokDosenSvc := service.NewBlokDosenService(blokDosenRepo, blokRepo, dosenRepo, tahunAkademikRepo)
	krsSvc := service.NewKrsService(krsRepo, mahasiswaRepo, tahunAkademikRepo, blokRepo)
	nilaiSvc := service.NewNilaiService(nilaiRepo, blokRepo, tahunAkademikRepo, blokDosenRepo)
	transkripSvc := service.NewTranskripService(transkripRepo, mahasiswaRepo)
	koasSvc := service.NewKoasService(koasRepo)

	// Handlers
	healthHandler := handler.NewHealthHandler(healthSvc)
	mahasiswaHandler := handler.NewMahasiswaHandler(mahasiswaSvc)
	dosenHandler := handler.NewDosenHandler(dosenSvc)
	tahunAkademikHandler := handler.NewTahunAkademikHandler(tahunAkademikSvc)
	blokHandler := handler.NewBlokHandler(blokSvc)
	authHandler := handler.NewAuthHandler(authSvc)
	blokDosenHandler := handler.NewBlokDosenHandler(blokDosenSvc)
	krsHandler := handler.NewKrsHandler(krsSvc)
	nilaiHandler := handler.NewNilaiHandler(nilaiSvc)
	transkripHandler := handler.NewTranskripHandler(transkripSvc)
	koasHandler := handler.NewKoasHandler(koasSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS(cfg.CORSOrigin))

	r.Route("/api/v1", func(api chi.Router) {
		// Public routes
		api.Get("/health", healthHandler.Check)
		api.Post("/auth/login", authHandler.Login)
		api.Post("/auth/refresh", authHandler.Refresh)
		api.Post("/auth/logout", authHandler.Logout)

		// Protected routes
		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Authenticate(cfg.JWTSecret))

			protected.Get("/auth/me", authHandler.Me)

			// Mahasiswa: admin full CRUD; mahasiswa can view own profile via GET /{id}
			protected.Route("/mahasiswa", func(mr chi.Router) {
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Get("/", mahasiswaHandler.List)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/", mahasiswaHandler.Create)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik, domain.RoleMahasiswa)).Get("/{id}", mahasiswaHandler.GetByID)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/{id}", mahasiswaHandler.Update)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/{id}", mahasiswaHandler.Delete)
			})

			// Dosen: admin only
			protected.Route("/dosen", func(dr chi.Router) {
				dr.Use(middleware.RequireRoles(domain.RoleAdminAkademik))
				dr.Get("/", dosenHandler.List)
				dr.Post("/", dosenHandler.Create)
				dr.Get("/{id}", dosenHandler.GetByID)
				dr.Put("/{id}", dosenHandler.Update)
				dr.Delete("/{id}", dosenHandler.Delete)
			})

			// Tahun Akademik: read for all authenticated; write for admin
			protected.Route("/tahun-akademik", func(tr chi.Router) {
				tr.Get("/", tahunAkademikHandler.List)
				tr.Get("/{id}", tahunAkademikHandler.GetByID)
				tr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/", tahunAkademikHandler.Create)
				tr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/{id}", tahunAkademikHandler.Update)
				tr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/{id}", tahunAkademikHandler.Delete)
			})

			// Blok & Penugasan Dosen
			protected.Route("/blok", func(br chi.Router) {
				br.Get("/", blokHandler.List)
				br.Get("/{id}", blokHandler.GetByID)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/", blokHandler.Create)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/{id}", blokHandler.Update)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/{id}", blokHandler.Delete)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/{id}/dosen", blokDosenHandler.Assign)
			})

			protected.With(middleware.RequireRoles(domain.RoleAdminAkademik, domain.RoleDosen)).Get("/blok-dosen", blokDosenHandler.List)

			// KRS Blok (Mahasiswa self-only or Admin Akademik)
			protected.Route("/krs", func(kr chi.Router) {
				kr.Use(middleware.RequireRoles(domain.RoleMahasiswa, domain.RoleAdminAkademik))
				kr.Get("/", krsHandler.List)
				kr.Get("/overview", krsHandler.Overview)
				kr.Post("/", krsHandler.Register)
			})

			// Level 3: Penilaian Multi-Komponen, Remedial, Lock, Override, & Audit Log
			protected.With(middleware.RequireRoles(domain.RoleDosen, domain.RoleAdminAkademik)).
				Get("/dosen/blok/{blokId}/peserta", nilaiHandler.GetPeserta)

			protected.Route("/nilai", func(nr chi.Router) {
				nr.With(middleware.RequireRoles(domain.RoleDosen, domain.RoleAdminAkademik)).
					Put("/{krsBlokId}", nilaiHandler.Upsert)
				nr.With(middleware.RequireRoles(domain.RoleDosen, domain.RoleAdminAkademik)).
					Post("/{krsBlokId}/remedial", nilaiHandler.InputRemedial)
				nr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).
					Post("/{krsBlokId}/override", nilaiHandler.AdminOverride)
				nr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).
					Post("/{krsBlokId}/lock", nilaiHandler.Lock)
				nr.With(middleware.RequireRoles(domain.RoleDosen, domain.RoleAdminAkademik)).
					Get("/{krsBlokId}/audit-logs", nilaiHandler.ListAuditLogs)
			})

			// Level 3: Transkrip Akademik & Ekspor CSV/PDF
			protected.Route("/transkrip", func(tr chi.Router) {
				tr.Use(middleware.RequireRoles(domain.RoleMahasiswa, domain.RoleAdminAkademik))
				tr.Get("/{mahasiswaId}", transkripHandler.Get)
				tr.Get("/{mahasiswaId}/export", transkripHandler.Export)
			})

			// Level 4A: Master & Penjadwalan Rotasi Koas
			protected.Route("/koas", func(kr chi.Router) {
				kr.Get("/master", koasHandler.GetMaster)
				kr.Get("/jadwal", koasHandler.ListJadwal)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/jadwal/generate", koasHandler.Generate)

				kr.Get("/rumah-sakit", koasHandler.ListRumahSakit)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/rumah-sakit", koasHandler.CreateRumahSakit)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/rumah-sakit/{id}", koasHandler.UpdateRumahSakit)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/rumah-sakit/{id}", koasHandler.DeleteRumahSakit)

				kr.Get("/departemen", koasHandler.ListDepartemen)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/departemen", koasHandler.CreateDepartemen)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/departemen/{id}", koasHandler.UpdateDepartemen)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/departemen/{id}", koasHandler.DeleteDepartemen)

				kr.Get("/periode", koasHandler.ListPeriode)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/periode", koasHandler.CreatePeriode)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/periode/{id}", koasHandler.UpdatePeriode)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/periode/{id}", koasHandler.DeletePeriode)

				kr.Get("/kapasitas", koasHandler.ListKapasitas)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/kapasitas", koasHandler.UpsertKapasitas)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/kapasitas", koasHandler.UpsertKapasitas)
				kr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/kapasitas/{id}", koasHandler.DeleteKapasitas)
			})

			protected.Route("/rotasi-koas", func(rk chi.Router) {
				rk.Get("/jadwal", koasHandler.ListJadwal)
				rk.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/generate", koasHandler.Generate)
			})
		})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("siakad-kedokteran API listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
