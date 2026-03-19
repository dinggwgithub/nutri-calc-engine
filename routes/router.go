package routes

import (
	"nutrition-goal-system/controllers"

	_ "nutrition-goal-system/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Swagger文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API路由组
	api := r.Group("/api")
	{
		nutrient := api.Group("/nutrient")
		{
			nutrient.GET("/average", controllers.GetNutrientAverage)
			nutrient.POST("/average/batch", controllers.BatchGetNutrientAverage)
		}
	}

	return r
}
