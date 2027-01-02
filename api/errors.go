package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/franklindh/catat/util"
	"github.com/gin-gonic/gin"
)

const serverErrorMessage = "terjadi kesalahan di server"

// serverError mencatat detail di log dan mengirim pesan generik ke klien.
func serverError(ctx *gin.Context, err error) {
	// FullPath adalah pola route, jadi query string (misalnya kode OAuth) tidak ikut.
	log.Printf("internal error: %s %s: %v", ctx.Request.Method, ctx.FullPath(), err)
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": serverErrorMessage})
}

// accountGone menjawab 401 untuk token milik akun yang sudah dihapus.
func accountGone(ctx *gin.Context) {
	ctx.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse(errors.New("account no longer exists")))
}
