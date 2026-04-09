package app

import (
	"context"
	"io"
	"modexcel/config"
	"modexcel/internal/dao"
	application "modexcel/internal/http"
	"modexcel/internal/infra/database"
	"modexcel/internal/infra/queue"
	"modexcel/internal/infra/utils"
	"modexcel/internal/lock"
	"modexcel/internal/service"
	"modexcel/logs"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type App struct {
	q        *queue.Queue
	dbclient *mongo.Client
	server   *http.Server
}

// 装配函数
func NewApp(w io.Writer) *App {
	taskCache := database.NewTaskCache()
	taskQ := queue.NewQueue(config.GlobalConfig.Server.QueueSize, config.GlobalConfig.Server.Goroutines)
	dap := dao.NewBatchOperationDao(database.Db.BatchOpCollection, database.Db.HistoryCollection)
	connPoll := utils.NewConnsPoll()
	serverList, err := config.GetServerList()
	var HostList []string
	if err != nil {
		logs.Logger.Fatal("初始化服务器列表失败", zap.Error(err))
	}
	for _, en := range serverList.Servers {
		HostList = append(HostList, en.Host)
	}
	connPoll.InitPool(HostList, config.GlobalConfig.RemoteServer.Port, config.GlobalConfig.RemoteServer.User, config.GlobalConfig.RemoteServer.PassWord)
	service.InitService(dap, taskCache, lock.NewLock(), taskQ, connPoll)
	r := application.SetRouter(w)
	srv := &http.Server{
		Addr:    ":" + config.GlobalConfig.Server.Port,
		Handler: r,
	}
	return &App{q: taskQ,
		dbclient: database.Db.MongoClient,
		server:   srv}
}

// 运行函数
func (a *App) Run() {
	if err := a.server.ListenAndServe(); err != nil {
		logs.Logger.Info("listen Failed", zap.Error(err))
	}
}

func (a *App) ShutUp() {
	defer logs.Logger.Sync()
	if err := database.Disconnect(); err != nil {
		logs.Logger.Info("关闭数据库连接失败", zap.Error(err))
	}
	// 关闭所有任务id
	a.q.ShutDone()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	logs.Logger.Info("Shutdown Server ...")
	if err := a.server.Shutdown(ctx); err != nil {
		logs.Logger.Error("Server Shutdown:")
	}
	logs.Logger.Info("Server exiting")
	// todo 关闭ftp连接
}
