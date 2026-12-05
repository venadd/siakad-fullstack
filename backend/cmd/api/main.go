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

	// Services
	healthSvc := service.NewHealthService(db)
	mahasiswaSvc := service.NewMahasiswaService(mahasiswaRepo)
	dosenSvc := service.NewDosenService(dosenRepo)
	tahunAkademikSvc := service.NewTahunAkademikService(tahunAkademikRepo)
	blokSvc := service.NewBlokService(blokRepo)

	// Handlers
	healthHandler := handler.NewHealthHandler(healthSvc)
	mahasiswaHandler := handler.NewMahasiswaHandler(mahasiswaSvc)
	dosenHandler := handler.NewDosenHandler(dosenSvc)
	tahunAkademikHandler := handler.NewTahunAkademikHandler(tahunAkademikSvc)
	blokHandler := handler.NewBlokHandler(blokSvc)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS(cfg.CORSOrigin))

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", healthHandler.Check)

		api.Route("/mahasiswa", func(mr chi.Router) {
			mr.Get("/", mahasiswaHandler.List)
			mr.Post("/", mahasiswaHandler.Create)
			mr.Get("/{id}", mahasiswaHandler.GetByID)
			mr.Put("/{id}", mahasiswaHandler.Update)
			mr.Delete("/{id}", mahasiswaHandler.Delete)
		})

		api.Route("/dosen", func(dr chi.Router) {
			dr.Get("/", dosenHandler.List)
			dr.Post("/", dosenHandler.Create)
			dr.Get("/{id}", dosenHandler.GetByID)
			dr.Put("/{id}", dosenHandler.Update)
			dr.Delete("/{id}", dosenHandler.Delete)
		})

		api.Route("/tahun-akademik", func(tr chi.Router) {
			tr.Get("/", tahunAkademikHandler.List)
			tr.Post("/", tahunAkademikHandler.Create)
			tr.Get("/{id}", tahunAkademikHandler.GetByID)
			tr.Put("/{id}", tahunAkademikHandler.Update)
			tr.Delete("/{id}", tahunAkademikHandler.Delete)
		})

		api.Route("/blok", func(br chi.Router) {
			br.Get("/", blokHandler.List)
			br.Post("/", blokHandler.Create)
			br.Get("/{id}", blokHandler.GetByID)
			br.Put("/{id}", blokHandler.Update)
			br.Delete("/{id}", blokHandler.Delete)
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
