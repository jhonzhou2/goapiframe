package main

import (
	"github.com/gin-gonic/gin"
	"goapiframe/database"
	"goapiframe/routes"
)

func main() {
	// 连接数据库
	database.Connect()

	// 启动 Gin 服务器
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 加载路由
	routes.Routes(r)

	r.Run(":3397") // listen and serve on 0.0.0.0:3397
}
