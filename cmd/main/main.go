package main

import (
	"fmt"
	"go.uber.org/zap"
	app2 "modexcel/internal/app"
	"modexcel/internal/infra/database"
	"modexcel/logs"
	"os"
	"os/signal"
	"syscall"
)
import "modexcel/config"

// @title           ModExcel API
// @version         1.0
// @description     Excel 修改工具 API 文档
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      10.168.72.72:8081
// @BasePath  /api/v1

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	// 初始化配置
	config.InitConfig(nil, nil)
	w := logs.GetLogsWriter()
	logs.InitLogger(w)
	if err := database.InitMongo(); err != nil {
		fmt.Println("启动mongo", err.Error())
	}
	logs.Logger.Info("启动mongo成功")
	app := app2.NewApp(w)
	logs.Logger.Info("App is running, server listening ", zap.String("port", config.GlobalConfig.Server.Port))
	go app.Run()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	app.ShutUp()
}
