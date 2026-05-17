package routes

import (
	"mahasiswa-management/backend/config"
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
	agentPlanner := services.NewDeepSeekPlanner(
		config.Env("DEEPSEEK_API_KEY", ""),
		config.Env("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		config.Env("DEEPSEEK_MODEL", "deepseek-v4-flash"),
	).WithContextProvider(services.NewBackendAgentContextProvider(jurusanService, mahasiswaService))
	fastPlanner := services.NewFastPlanner(jurusanService, mahasiswaService, agentPlanner)
	agentExecutor := services.NewActionExecutor(jurusanService, mahasiswaService)
	agentService := services.NewAgentService(fastPlanner, agentExecutor)

	jurusanController := controllers.NewJurusanController(jurusanService)
	mahasiswaController := controllers.NewMahasiswaController(mahasiswaService)
	dashboardController := controllers.NewDashboardController(dashboardRepo)
	aiController := controllers.NewAIController(agentService)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api")
	{
		api.GET("/dashboard/summary", dashboardController.Summary)

		api.POST("/ai/agent", aiController.Agent)
		api.POST("/ai/agent/execute", aiController.Execute)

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
