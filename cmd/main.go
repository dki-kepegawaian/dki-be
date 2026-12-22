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

	"github.com/Caknoooo/go-gin-clean-starter/docs"
	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/modules/akun"
	"github.com/Caknoooo/go-gin-clean-starter/modules/anjab"
	"github.com/Caknoooo/go-gin-clean-starter/modules/arsip"
	"github.com/Caknoooo/go-gin-clean-starter/modules/auth"
	"github.com/Caknoooo/go-gin-clean-starter/modules/cuti"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dapodik"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dasbor"
	dasborService "github.com/Caknoooo/go-gin-clean-starter/modules/dasbor/service"
	"github.com/Caknoooo/go-gin-clean-starter/modules/disiplin"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dokumen"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kenaikanpangkat"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja"
	"github.com/Caknoooo/go-gin-clean-starter/modules/notifikasi"
	"github.com/Caknoooo/go-gin-clean-starter/modules/pendidik"
	"github.com/Caknoooo/go-gin-clean-starter/modules/pensiun"
	"github.com/Caknoooo/go-gin-clean-starter/modules/sekolah"
	"github.com/Caknoooo/go-gin-clean-starter/modules/surat"
	"github.com/Caknoooo/go-gin-clean-starter/modules/user"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/Caknoooo/go-gin-clean-starter/providers"
	"github.com/Caknoooo/go-gin-clean-starter/script"
	"github.com/samber/do"

	"github.com/common-nighthawk/go-figure"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func args(injector *do.Injector) bool {
	if len(os.Args) > 1 {
		flag := script.Commands(injector)
		return flag
	}

	return true
}

func run(server *gin.Engine) {
	server.Static("/assets", "./assets")

	port := os.Getenv("GOLANG_PORT")
	if port == "" {
		port = "8888"
	}

	var serve string
	if os.Getenv("APP_ENV") == "localhost" {
		serve = "0.0.0.0:" + port
	} else {
		serve = ":" + port
	}

	myFigure := figure.NewColorFigure("Caknoo", "", "green", true)
	myFigure.Print()

	srv := &http.Server{
		Addr:              serve,
		Handler:           server,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Graceful shutdown: saat deploy, Docker mengirim SIGTERM. Berhenti menerima koneksi
	// baru, beri waktu request yang sedang berjalan selesai, baru keluar.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error running server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("sinyal berhenti diterima, menutup server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown tidak bersih: %v", err)
	}
}

func main() {
	var (
		injector = do.New()
	)

	providers.RegisterDependencies(injector)

	if !args(injector) {
		return
	}

	// Log akses tanpa /healthz dan /readyz supaya probe tidak memenuhi log.
	server := gin.New()
	server.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/healthz", "/readyz"}}), gin.Recovery())
	server.MaxMultipartMemory = 8 << 20
	// Batas body di aplikasi, tidak bergantung pada nginx: JSON 1 MiB, multipart 11 MiB (berkas maks 10 MB).
	server.Use(middlewares.BatasiBody(1<<20, 11<<20))
	server.Use(middlewares.CORSMiddleware())

	// Liveness: proses hidup. Readiness: siap melayani (database terjangkau).
	db := do.MustInvokeNamed[*gorm.DB](injector, constants.DB)
	server.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	server.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err == nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			err = sqlDB.PingContext(ctx)
		}
		if err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusOK)
	})

	// Register module routes
	user.RegisterRoutes(server, injector)
	auth.RegisterRoutes(server, injector)
	akun.RegisterRoutes(server, injector)
	arsip.RegisterRoutes(server, injector)
	dasbor.RegisterRoutes(server, injector)
	sekolah.RegisterRoutes(server, injector)
	pendidik.RegisterRoutes(server, injector)
	dokumen.RegisterRoutes(server, injector)
	notifikasi.RegisterRoutes(server, injector)
	cuti.RegisterRoutes(server, injector)
	dapodik.RegisterRoutes(server, injector)
	kinerja.RegisterRoutes(server, injector)
	anjab.RegisterRoutes(server, injector)
	pensiun.RegisterRoutes(server, injector)
	kenaikanpangkat.RegisterRoutes(server, injector)
	disiplin.RegisterRoutes(server, injector)
	surat.RegisterRoutes(server, injector)

	// Dokumentasi API (Scalar) di /docs
	docs.RegisterRoutes(server)

	// Pengingat "tenggat terlewat" tiap pagi; PENGINGAT_TENGGAT=false mematikannya.
	if os.Getenv("PENGINGAT_TENGGAT") != "false" {
		go do.MustInvoke[dasborService.DasborService](injector).JalankanPengingat(context.Background())
	}

	run(server)
}
