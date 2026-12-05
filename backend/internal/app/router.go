package app

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/config"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/handler"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/repository"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

// NewRouter constructs the production HTTP router with all repositories, services, handlers, and middleware.
func NewRouter(db *sql.DB, cfg *config.Config) http.Handler {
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
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS(cfg.CORSOrigin))

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", healthHandler.Check)
		api.Post("/auth/login", authHandler.Login)
		api.Post("/auth/refresh", authHandler.Refresh)
		api.Post("/auth/logout", authHandler.Logout)

		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Authenticate(cfg.JWTSecret))
			protected.Get("/auth/me", authHandler.Me)

			protected.Route("/mahasiswa", func(mr chi.Router) {
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Get("/", mahasiswaHandler.List)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/", mahasiswaHandler.Create)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik, domain.RoleMahasiswa)).Get("/{id}", mahasiswaHandler.GetByID)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/{id}", mahasiswaHandler.Update)
				mr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/{id}", mahasiswaHandler.Delete)
			})

			protected.Route("/dosen", func(dr chi.Router) {
				dr.Use(middleware.RequireRoles(domain.RoleAdminAkademik))
				dr.Get("/", dosenHandler.List)
				dr.Post("/", dosenHandler.Create)
				dr.Get("/{id}", dosenHandler.GetByID)
				dr.Put("/{id}", dosenHandler.Update)
				dr.Delete("/{id}", dosenHandler.Delete)
			})

			protected.Route("/tahun-akademik", func(tr chi.Router) {
				tr.Get("/", tahunAkademikHandler.List)
				tr.Get("/{id}", tahunAkademikHandler.GetByID)
				tr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/", tahunAkademikHandler.Create)
				tr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/{id}", tahunAkademikHandler.Update)
				tr.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/{id}", tahunAkademikHandler.Delete)
			})

			protected.Route("/blok", func(br chi.Router) {
				br.Get("/", blokHandler.List)
				br.Get("/{id}", blokHandler.GetByID)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/", blokHandler.Create)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Put("/{id}", blokHandler.Update)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Delete("/{id}", blokHandler.Delete)
				br.With(middleware.RequireRoles(domain.RoleAdminAkademik)).Post("/{id}/dosen", blokDosenHandler.Assign)
			})

			protected.With(middleware.RequireRoles(domain.RoleAdminAkademik, domain.RoleDosen)).Get("/blok-dosen", blokDosenHandler.List)

			protected.Route("/krs", func(kr chi.Router) {
				kr.Use(middleware.RequireRoles(domain.RoleMahasiswa, domain.RoleAdminAkademik))
				kr.Get("/", krsHandler.List)
				kr.Get("/overview", krsHandler.Overview)
				kr.Post("/", krsHandler.Register)
			})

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

			protected.Route("/transkrip", func(tr chi.Router) {
				tr.Use(middleware.RequireRoles(domain.RoleMahasiswa, domain.RoleAdminAkademik))
				tr.Get("/{mahasiswaId}", transkripHandler.Get)
				tr.Get("/{mahasiswaId}/export", transkripHandler.Export)
			})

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

	return r
}
