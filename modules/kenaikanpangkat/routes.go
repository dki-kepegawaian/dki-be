package kenaikanpangkat

import (
	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/modules/auth/service"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kenaikanpangkat/controller"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"gorm.io/gorm"
)

func RegisterRoutes(server *gin.Engine, injector *do.Injector) {
	c := do.MustInvoke[controller.KenaikanPangkatController](injector)
	jwt := do.MustInvokeNamed[service.JWTService](injector, constants.JWTService)
	db := do.MustInvokeNamed[*gorm.DB](injector, constants.DB)

	semua := middlewares.Authorize(db) // scope sekolah/Sudin diterapkan di query
	operator := middlewares.Authorize(db, constants.ENUM_ROLE_OPERATOR_SEKOLAH)
	staf := middlewares.Authorize(db, constants.ENUM_ROLE_STAF_SUDIN)

	stafAdmin := middlewares.Authorize(db, constants.ENUM_ROLE_STAF_SUDIN, constants.ENUM_ROLE_ADMIN)

	r := server.Group("/api/kenaikan-pangkat", middlewares.Authenticate(jwt))
	r.GET("", semua, c.Daftar)
	r.GET("/ringkasan", semua, c.Ringkasan)
	r.GET("/pengaturan", semua, c.Pengaturan)
	r.PUT("/pengaturan", staf, c.UbahPengaturan)
	r.GET("/perkiraan", semua, c.Perkiraan)
	r.GET("/memenuhi-syarat", semua, c.MemenuhiSyarat)
	r.GET("/:id", semua, c.Detail)

	r.POST("/berkas", operator, c.UnggahBerkas)
	r.POST("", operator, c.Ajukan)
	r.POST("/:id/perbaikan", operator, c.Perbaiki)
	r.POST("/:id/batalkan", operator, c.Batalkan)

	r.POST("/:id/verifikasi", staf, c.Verifikasi)
	r.POST("/kirim-bkd", staf, c.KirimBKD)
	r.POST("/:id/tolak-bkd", staf, c.TolakBKD)
	r.POST("/:id/sk", stafAdmin, c.UnggahSK) // admin hanya untuk guru yang sudah pindah Sudin
}
