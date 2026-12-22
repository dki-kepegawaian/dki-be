// Package halaman membaca parameter halaman (page, per_page, search, sort, order).
package halaman

import (
	"strconv"

	"github.com/Caknoooo/go-pagination"
	"github.com/gin-gonic/gin"
)

// Maks adalah per_page terbesar. Pustaka go-pagination diam-diam kembali ke 10 baris
// bila per_page di atas 100; di sini nilainya dibatasi ke Maks.
const Maks = 1000

func Bind(ctx *gin.Context) pagination.PaginationRequest {
	p := pagination.BindPagination(ctx)
	if n, err := strconv.Atoi(ctx.Query("per_page")); err == nil && n > 100 {
		p.PerPage = min(n, Maks)
	}
	return p
}
