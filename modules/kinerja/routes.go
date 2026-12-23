package kinerja

import (
	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/modules/auth/service"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/controller"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"gorm.io/gorm"
)

func RegisterRoutes(server *gin.Engine, injector *do.Injector) {
	c := do.MustInvoke[controller.KinerjaController](injector)
	l := do.MustInvoke[controller.LogbookController](injector)
	jwt := do.MustInvokeNamed[service.JWTService](injector, constants.JWTService)
	db := do.MustInvokeNamed[*gorm.DB](injector, constants.DB)

	semua := middlewares.Authorize(db) // scope sekolah/Sudin diterapkan di query
	operator := middlewares.Authorize(db, constants.ENUM_ROLE_OPERATOR_SEKOLAH)
	staf := middlewares.Authorize(db, constants.ENUM_ROLE_STAF_SUDIN)

	r := server.Group("/api/kinerja-p3k", middlewares.Authenticate(jwt))
	r.GET("", semua, c.Daftar)
	r.GET("/ringkasan", semua, c.Ringkasan)
	r.GET("/pegawai", semua, c.Pegawai)
	r.GET("/:id", semua, c.Detail)

	r.POST("", operator, c.Buat)
	r.PUT("/:id", operator, c.UbahNilai)
	r.POST("/:id/dokumen", operator, c.BuatDokumen)

	r.POST("/:id/final", staf, c.Finalkan)
	r.POST("/:id/buka-kembali", staf, c.BukaKembali)

	// Logbook harian
	r.GET("/logbook", semua, l.Bulan)
	r.GET("/logbook/rekap", semua, l.Rekap)
	r.POST("/logbook", operator, l.Buat)
	r.POST("/logbook/ajukan", operator, l.Ajukan)
	r.PUT("/logbook/:id", operator, l.Ubah)
	r.DELETE("/logbook/:id", operator, l.Hapus)
	r.POST("/logbook/:id/setujui", staf, l.Setujui)
	r.POST("/logbook/:id/kembalikan", staf, l.Kembalikan)
}
