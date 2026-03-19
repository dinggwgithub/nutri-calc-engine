package main

import (
	"nutrition-goal-system/config"
	"nutrition-goal-system/routes"
)

// @title 营养数据API
// @version 1.0
// @description 营养目标系统API接口
// @host localhost:8080
// @BasePath /api
func main() {
	// 初始化数据库
	config.InitDB()

	// 设置路由
	r := routes.SetupRouter()

	// 启动服务器
	r.Run(":8080")
}
