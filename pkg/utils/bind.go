package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/jackc/pgx/v5/pgconn"
)

// Bind mengisi req dari request. Bila datanya tidak sah, jawaban 400 sudah dikirim dan
// hasilnya false; controller tinggal return.
func Bind(ctx *gin.Context, req any, b binding.Binding) bool {
	if err := ctx.ShouldBindWith(req, b); err != nil {
		RespondError(ctx, "data tidak valid", ErrValidasi(err))
		return false
	}
	return true
}

// Duplikat: true bila err adalah pelanggaran unique index PostgreSQL.
func Duplikat(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
