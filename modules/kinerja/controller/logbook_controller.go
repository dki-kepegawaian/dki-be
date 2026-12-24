package controller

import (
	"net/http"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/dto"
	"github.com/Caknoooo/go-gin-clean-starter/modules/kinerja/service"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/halaman"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/Caknoooo/go-pagination"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type LogbookController interface {
	Bulan(ctx *gin.Context)
	Rekap(ctx *gin.Context)
	Buat(ctx *gin.Context)
	Ubah(ctx *gin.Context)
	Hapus(ctx *gin.Context)
	Ajukan(ctx *gin.Context)
	Setujui(ctx *gin.Context)
	Kembalikan(ctx *gin.Context)
}

type logbookController struct {
	service service.LogbookService
}

func NewLogbookController(s service.LogbookService) LogbookController {
	return &logbookController{service: s}
}

func bulan(ctx *gin.Context) (time.Time, bool) {
	t, err := time.Parse("2006-01", ctx.Query("bulan"))
	if err != nil {
		utils.RespondError(ctx, "data tidak valid", utils.ErrBadRequest("bulan harus berformat YYYY-MM"))
		return t, false
	}
	return t, true
}

func balas(ctx *gin.Context, kode int, berhasil, gagal string, data any, err error) {
	if err != nil {
		utils.RespondError(ctx, gagal, err)
		return
	}
	ctx.JSON(kode, utils.BuildResponseSuccess(berhasil, data))
}

func (c *logbookController) Bulan(ctx *gin.Context) {
	awal, ok := bulan(ctx)
	if !ok {
		return
	}
	res, err := c.service.Bulan(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Query("pendidik_id"), awal)
	balas(ctx, http.StatusOK, "berhasil mengambil logbook", "gagal mengambil logbook", res, err)
}

func (c *logbookController) Rekap(ctx *gin.Context) {
	awal, ok := bulan(ctx)
	if !ok {
		return
	}
	p := halaman.Bind(ctx)
	items, total, err := c.service.Rekap(ctx.Request.Context(), middlewares.Actor(ctx), p.Search, awal, p.GetOffset(), p.GetLimit())
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil rekap logbook", err)
		return
	}
	ctx.JSON(http.StatusOK, pagination.NewPaginatedResponse(http.StatusOK, "berhasil mengambil rekap logbook", items, pagination.CalculatePagination(p, total)))
}

func (c *logbookController) Buat(ctx *gin.Context) {
	var req dto.LogbookBuatRequest
	if !utils.Bind(ctx, &req, binding.FormMultipart) {
		return
	}
	res, err := c.service.Buat(ctx.Request.Context(), middlewares.Actor(ctx), req)
	balas(ctx, http.StatusCreated, "logbook tersimpan", "gagal menyimpan logbook", res, err)
}

func (c *logbookController) Ubah(ctx *gin.Context) {
	var req dto.LogbookRequest
	if !utils.Bind(ctx, &req, binding.FormMultipart) {
		return
	}
	res, err := c.service.Ubah(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	balas(ctx, http.StatusOK, "logbook tersimpan", "gagal menyimpan logbook", res, err)
}

func (c *logbookController) Hapus(ctx *gin.Context) {
	err := c.service.Hapus(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"))
	balas(ctx, http.StatusOK, "logbook dihapus", "gagal menghapus logbook", nil, err)
}

func (c *logbookController) Ajukan(ctx *gin.Context) {
	var req dto.LogbookAjukanRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	n, err := c.service.Ajukan(ctx.Request.Context(), middlewares.Actor(ctx), req)
	balas(ctx, http.StatusOK, "logbook diajukan", "gagal mengajukan logbook", gin.H{"jumlah": n}, err)
}

func (c *logbookController) Setujui(ctx *gin.Context) {
	var req dto.LogbookSetujuiRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	res, err := c.service.Setujui(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	balas(ctx, http.StatusOK, "logbook terverifikasi", "gagal memverifikasi logbook", res, err)
}

func (c *logbookController) Kembalikan(ctx *gin.Context) {
	var req dto.LogbookKembalikanRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	res, err := c.service.Kembalikan(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	balas(ctx, http.StatusOK, "logbook dikembalikan", "gagal mengembalikan logbook", res, err)
}
