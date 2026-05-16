package routes

import (
	"mahasiswa-management/backend/controllers"
	"mahasiswa-management/backend/repositories"
	"mahasiswa-management/backend/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func Register(router *gin.Engine, db *gorm.DB) {
	jurusanRepo := repositories.NewJurusanRepository(db)
	mahasiswaRepo := repositories.NewMahasiswaRepository(db)
	dashboardRepo := repositories.NewDashboardRepository(db)

	jurusanService := services.NewJurusanService(jurusanRepo)
	mahasiswaService := services.NewMahasiswaService(mahasiswaRepo, jurusanRepo)

	jurusanController := controllers.NewJurusanController(jurusanService)
	mahasiswaController := controllers.NewMahasiswaController(mahasiswaService)
	dashboardController := controllers.NewDashboardController(dashboardRepo)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")
	{
		api.GET("/dashboard/summary", dashboardController.Summary)

		api.GET("/jurusan", jurusanController.List)
		api.GET("/jurusan/:id", jurusanController.Detail)
		api.POST("/jurusan", jurusanController.Create)
		api.PUT("/jurusan/:id", jurusanController.Update)
		api.DELETE("/jurusan/:id", jurusanController.Delete)

		api.GET("/mahasiswa", mahasiswaController.List)
		api.GET("/mahasiswa/:id", mahasiswaController.Detail)
		api.POST("/mahasiswa", mahasiswaController.Create)
		api.PUT("/mahasiswa/:id", mahasiswaController.Update)
		api.DELETE("/mahasiswa/:id", mahasiswaController.Delete)
	}
}
