package controller

import (
	"net/http"
	"strings"

	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dapodik/dto"
	"github.com/Caknoooo/go-gin-clean-starter/modules/dapodik/service"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/halaman"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/Caknoooo/go-pagination"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type DapodikController interface {
	Ajukan(ctx *gin.Context)
	Daftar(ctx *gin.Context)
	Ringkasan(ctx *gin.Context)
	Detail(ctx *gin.Context)
	Lengkapi(ctx *gin.Context)
	Batalkan(ctx *gin.Context)
	Tinjau(ctx *gin.Context)
	Layanan(ctx *gin.Context)
	TambahLayanan(ctx *gin.Context)
	UbahLayanan(ctx *gin.Context)
}

type dapodikController struct {
	service service.DapodikService
}

func NewDapodikController(s service.DapodikService) DapodikController {
	return &dapodikController{service: s}
}

func (c *dapodikController) Ajukan(ctx *gin.Context) {
	var req dto.AjukanRequest
	if !utils.Bind(ctx, &req, binding.FormMultipart) {
		return
	}
	res, err := c.service.Ajukan(ctx.Request.Context(), middlewares.Actor(ctx), req)
	if err != nil {
		utils.RespondError(ctx, "gagal mengirim tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusCreated, utils.BuildResponseSuccess("tiket Dapodik terkirim", res))
}

func (c *dapodikController) Daftar(ctx *gin.Context) {
	p := halaman.Bind(ctx)
	var status []string
	if s := ctx.Query("status"); s != "" {
		status = strings.Split(s, ",")
	}
	items, total, err := c.service.Daftar(ctx.Request.Context(), middlewares.Actor(ctx), dto.Filter{
		Status:    status,
		Jenis:     ctx.Query("jenis"),
		SekolahID: ctx.Query("sekolah_id"),
		Search:    p.Search,
		Urut:      ctx.Query("urut"),
		Offset:    p.GetOffset(),
		Limit:     p.GetLimit(),
	})
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil daftar tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, pagination.NewPaginatedResponse(http.StatusOK, "berhasil mengambil daftar tiket Dapodik", items, pagination.CalculatePagination(p, total)))
}

func (c *dapodikController) Ringkasan(ctx *gin.Context) {
	res, err := c.service.Ringkasan(ctx.Request.Context(), middlewares.Actor(ctx))
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil ringkasan tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("berhasil mengambil ringkasan tiket Dapodik", res))
}

func (c *dapodikController) Detail(ctx *gin.Context) {
	res, err := c.service.Detail(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"))
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("berhasil mengambil tiket Dapodik", res))
}

func (c *dapodikController) Lengkapi(ctx *gin.Context) {
	var req dto.LengkapiRequest
	if !utils.Bind(ctx, &req, binding.FormMultipart) {
		return
	}
	res, err := c.service.Lengkapi(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	if err != nil {
		utils.RespondError(ctx, "gagal melengkapi tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("kelengkapan tiket terkirim", res))
}

func (c *dapodikController) Batalkan(ctx *gin.Context) {
	var req dto.BatalkanRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	res, err := c.service.Batalkan(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	if err != nil {
		utils.RespondError(ctx, "gagal membatalkan tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("tiket Dapodik dibatalkan", res))
}

func (c *dapodikController) Tinjau(ctx *gin.Context) {
	var req dto.TinjauRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	res, err := c.service.Tinjau(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	if err != nil {
		utils.RespondError(ctx, "gagal menyimpan tinjauan tiket Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("tinjauan tiket tersimpan", res))
}

func (c *dapodikController) Layanan(ctx *gin.Context) {
	res, err := c.service.Layanan(ctx.Request.Context())
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil layanan Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("berhasil mengambil layanan Dapodik", res))
}

func (c *dapodikController) TambahLayanan(ctx *gin.Context) {
	var req dto.LayananRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	res, err := c.service.TambahLayanan(ctx.Request.Context(), middlewares.Actor(ctx), req)
	if err != nil {
		utils.RespondError(ctx, "gagal menambah layanan Dapodik", err)
		return
	}
	ctx.JSON(http.StatusCreated, utils.BuildResponseSuccess("layanan Dapodik ditambahkan", res))
}

func (c *dapodikController) UbahLayanan(ctx *gin.Context) {
	var req dto.LayananRequest
	if !utils.Bind(ctx, &req, binding.JSON) {
		return
	}
	res, err := c.service.UbahLayanan(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("kode"), req)
	if err != nil {
		utils.RespondError(ctx, "gagal mengubah layanan Dapodik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("layanan Dapodik tersimpan", res))
}
