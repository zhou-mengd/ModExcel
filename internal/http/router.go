package application

import (
	"io"
	"modexcel/config"
	_ "modexcel/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetRouter(w io.Writer) *gin.Engine {
	gin.SetMode(config.GlobalConfig.Gin.RunMode)
	router := gin.New()
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{Output: w}))
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	// 跨域
	router.Use(Cors())

	// Swagger 路由
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 注册分组路由 (RESTful 风格)
	api := router.Group("/api/v1")
	{
		// 服务器相关
		servers := api.Group("/servers")
		{
			servers.GET("", ListServer)         // GET /api/v1/servers - 获取服务器列表
			servers.POST("/sync", ListServerUp) // POST /api/v1/servers/sync - 同步服务器列表
		}

		// Excel 相关
		excels := api.Group("/excels")
		{
			excels.GET("", ListExcel)                 // GET /api/v1/excels - 获取 excel 文件列表
			excels.GET("/content", GetContent)        // GET /api/v1/excels/content - 获取 sheet 内容
			excels.POST("/batch-update", ButchUpCell) // POST /api/v1/excels/batch-update - 批量修改内容
		}

		// 模版相关
		templates := api.Group("/templates")
		{
			templates.GET("", GetSavedMod)     // GET /api/v1/templates - 获取保存模版
			templates.POST("", SubmitSaved)    // POST /api/v1/templates - 保存模版
			templates.DELETE("/:id", DelSaved) // DELETE /api/v1/templates/:id - 删除模版
		}

		// 任务相关
		tasks := api.Group("/tasks")
		{
			tasks.POST("", LoadSaved)               // POST /api/v1/tasks - 加载并执行模版(创建任务)
			tasks.GET("/:id/status", GetTaskStatus) // GET /api/v1/tasks/:id/status - 获取任务状态
			tasks.GET("/next-id", GetTaskId)        // GET /api/v1/tasks/next-id - 获取新任务 ID
		}

		// 历史记录相关
		history := api.Group("/history")
		{
			history.GET("", GetHistory)        // get /api/v1/history - 加载最近20次的历史记录
			history.DELETE("/:id", DelHistory) // DELETE /api/v1/history/:id - 删除历史记录
		}

		// 系统相关
		system := api.Group("/system")
		{
			system.POST("/update", FilesUpdate) // POST /api/v1/system/update - 系统文件更新
		}
	}

	return router
}

func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
