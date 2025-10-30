package bioskop

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Initiator(router *gin.Engine, db *sql.DB) {
	api := router.Group("/api")
	{
		api.POST("/bioskop", CreateBioskopRouter(db))
		api.GET("/bioskop", GetAllBioskopRouter(db))
	}
}

func CreateBioskopRouter(db *sql.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			bioskopRepo = NewRepository(db)
			bioskopSrv  = NewService(bioskopRepo)
		)

		bioskop, err := bioskopSrv.CreateBioskopService(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"message": fmt.Sprintf("Data Bioskop berhasil ditambahkan"),
			"Bioskop": bioskop,
		})
	}
}

func GetAllBioskopRouter(db *sql.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			bioskopRepo = NewRepository(db)
			bioskopSrv  = NewService(bioskopRepo)
		)

		bioskop, err := bioskopSrv.GetAllBioskopService(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("successfully get all bioskop data"),
			"Bioskop": bioskop,
		})
	}
}
