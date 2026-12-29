package controller

import (
	"net/http"

	"github.com/Caknoooo/go-gin-clean-starter/database/entities"
	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/modules/pendidik/dto"
	"github.com/Caknoooo/go-gin-clean-starter/modules/pendidik/repository"
	"github.com/Caknoooo/go-gin-clean-starter/modules/pendidik/service"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/halaman"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/impor"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/utils"
	"github.com/Caknoooo/go-pagination"
	"github.com/gin-gonic/gin"
)

type PendidikController interface {
	Daftar(ctx *gin.Context)
	Detail(ctx *gin.Context)
	Tambah(ctx *gin.Context)
	Ubah(ctx *gin.Context)
	Templat(ctx *gin.Context)
	Impor(ctx *gin.Context)
}

type pendidikController struct {
	service service.PendidikService
}

func NewPendidikController(s service.PendidikService) PendidikController {
	return &pendidikController{service: s}
}

// tampilan menambahkan NIK utuh untuk pengelola data (staf Sudin dan admin); peran lain
// menerima NIK tersamar dari entitas.
func tampilan(actor entities.User, p entities.Pendidik) any {
	if actor.Role != constants.ENUM_ROLE_STAF_SUDIN && actor.Role != constants.ENUM_ROLE_ADMIN {
		return p
	}
	return struct {
		entities.Pendidik
		NIK string `json:"nik"`
	}{p, string(p.NIK)}
}

func (c *pendidikController) Daftar(ctx *gin.Context) {
	p := halaman.Bind(ctx)
	items, total, err := c.service.Daftar(ctx.Request.Context(), middlewares.Actor(ctx), repository.Filter{
		Search:            p.Search,
		SekolahID:         ctx.Query("sekolah_id"),
		StatusKepegawaian: ctx.Query("status_kepegawaian"),
		Kategori:          ctx.Query("kategori"),
		Offset:            p.GetOffset(),
		Limit:             p.GetLimit(),
	})
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil daftar pendidik", err)
		return
	}
	ctx.JSON(http.StatusOK, pagination.NewPaginatedResponse(http.StatusOK, "berhasil mengambil daftar pendidik", items, pagination.CalculatePagination(p, total)))
}

func (c *pendidikController) Detail(ctx *gin.Context) {
	item, err := c.service.Detail(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"))
	if err != nil {
		utils.RespondError(ctx, "gagal mengambil pendidik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("berhasil mengambil pendidik", tampilan(middlewares.Actor(ctx), item)))
}

func (c *pendidikController) Tambah(ctx *gin.Context) {
	var req dto.PendidikRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.RespondError(ctx, "data pendidik tidak valid", utils.ErrValidasi(err))
		return
	}
	item, err := c.service.Tambah(ctx.Request.Context(), middlewares.Actor(ctx), req)
	if err != nil {
		utils.RespondError(ctx, "gagal menambah pendidik", err)
		return
	}
	ctx.JSON(http.StatusCreated, utils.BuildResponseSuccess("berhasil menambah pendidik", tampilan(middlewares.Actor(ctx), item)))
}

func (c *pendidikController) Ubah(ctx *gin.Context) {
	var req dto.PendidikRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.RespondError(ctx, "data pendidik tidak valid", utils.ErrValidasi(err))
		return
	}
	item, err := c.service.Ubah(ctx.Request.Context(), middlewares.Actor(ctx), ctx.Param("id"), req)
	if err != nil {
		utils.RespondError(ctx, "gagal mengubah pendidik", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("berhasil mengubah pendidik", tampilan(middlewares.Actor(ctx), item)))
}

func (c *pendidikController) Templat(ctx *gin.Context) {
	data, err := c.service.Templat()
	if err != nil {
		utils.RespondError(ctx, "gagal membuat templat", err)
		return
	}
	impor.Unduh(ctx, data, "templat_guru.xlsx")
}

func (c *pendidikController) Impor(ctx *gin.Context) {
	var req impor.Request
	if err := ctx.ShouldBind(&req); err != nil {
		utils.RespondError(ctx, "berkas impor tidak valid", utils.ErrValidasi(err))
		return
	}
	res, err := c.service.Impor(ctx.Request.Context(), middlewares.Actor(ctx), req)
	if err != nil {
		utils.RespondError(ctx, "gagal mengimpor guru", err)
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess("hasil impor guru", res))
}
