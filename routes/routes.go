package routes

import (
	"github.com/gin-gonic/gin"
	"goapiframe/controllers"
)

func Routes(incomingRoutes *gin.Engine) {
	pluginExampleGroup := incomingRoutes.Group("/api/example")
	{
		// 创建 exampleController 实例
		exampleController := controllers.NewExampleController()
		pluginExampleGroup.POST("/test", exampleController.Test)
	}
}
