package application

import (
	"fmt"
	"modexcel/config"
	"modexcel/internal/infra/utils"
	"modexcel/internal/model/dto"
	"modexcel/internal/service"
	"modexcel/logs"
	"os"
	"path"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ListServer 获取服务器列表
// @Summary      获取服务器列表
// @Description  从配置文件加载并返回所有远程服务器的列表
// @Tags         servers
// @Produce      json
// @Success      200  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /servers [get]
func ListServer(c *gin.Context) {
	ret, err := service.GetAllServer()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, ret)
}

// ListServerUp 同步服务器列表
// @Summary      同步服务器列表
// @Description  手动同步最新的服务器配置信息
// @Tags         servers
// @Accept       json
// @Produce      json
// @Param        request  body      config.ServerList  true  "服务器列表配置"
// @Success      200      {object}  utils.Response
// @Failure      401      {object}  utils.Response
// @Router       /servers/sync [post]
func ListServerUp(c *gin.Context) {
	form := &config.ServerList{}
	if err := c.ShouldBindJSON(form); err != nil {
		utils.Fail(c, 401, "参数绑定错误"+err.Error())
		return
	}
	if err := service.UpAllServer(form); err != nil {
		logs.Logger.Error("更新失败", zap.Error(err))
		utils.Fail(c, 401, "更新文件失败"+err.Error())
		return
	}
	serverList, err := service.GetAllServer()
	if err != nil {
		logs.Logger.Error("读取失败", zap.Error(err))
		utils.Fail(c, 401, "读取文件失败"+err.Error())
		return
	}
	// todo 增加ftp和 shell链接
	utils.Success(c, serverList)
}

// ListExcel 获取Excel文件列表
// @Summary      获取 Excel 文件列表
// @Description  返回所有可用的 Excel 文件名称
// @Tags         excels
// @Produce      json
// @Success      200  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /excels [get]
func ListExcel(c *gin.Context) {
	files, err := service.GetAllExcelNames()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, files)
}

// GetContent 获取Sheet内容
// @Summary      获取指定 Excel 文件的 Sheet 内容
// @Description  根据文件名获取 Excel 的内容
// @Tags         excels
// @Produce      json
// @Param        fileName  query     string  true  "Excel 文件名"
// @Success      200       {object}  utils.Response
// @Failure      401       {object}  utils.Response
// @Failure      500       {object}  utils.Response
// @Router       /excels/content [get]
func GetContent(c *gin.Context) {
	fileName, ok := c.GetQuery("fileName")
	if !ok {
		logs.Logger.Info("[GetContent]上传参数失败, 没有上传参数file-name")
		utils.Fail(c, 401, "没有上传参数file-name")
		return
	}
	logs.Logger.Info("[GetContent]", zap.String("文件", fileName))
	data, err := service.GetExcelFileByName(fileName)
	if err != nil {
		logs.Logger.Error("[GetContent] failed", zap.Error(err))
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, data)
}

// GetTaskId 获取任务ID
// @Summary      获取新任务 ID
// @Description  生成一个新的任务 ID 用于后续异步操作
// @Tags         tasks
// @Produce      json
// @Success      200  {object}  utils.Response
// @Router       /tasks/next-id [get]
func GetTaskId(c *gin.Context) {
	taskId := service.GetTaskId()
	utils.Success(c, taskId)
}

// ButchUpCell 批量修改内容
// @Summary      批量修改 Excel 内容
// @Description  异步提交批量更新 Excel 单元格的任务
// @Tags         excels
// @Accept       json
// @Produce      json
// @Param        request  body      dto.BatchUpdateRequest  true  "批量修改请求"
// @Success      200      {object}  utils.Response
// @Failure      400      {object}  utils.Response
// @Failure      500      {object}  utils.Response
// @Router       /excels/batch-update [post]
func ButchUpCell(c *gin.Context) {
	var req dto.BatchUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logs.Logger.Info("[ButchUpCell]获取参数失败", zap.Error(err))
		utils.BindingParmFail(c, &req, err)
		return
	}
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	tempdir := path.Join(dir, config.GlobalConfig.Excel.TempPath, req.Server)
	err = service.AsyncBatchUpExcel(req, tempdir, config.GlobalConfig.Excel.RemotePath)
	if err != nil {
		logs.Logger.Error("[ButchUpCell] 批量更新失败", zap.Error(err))
		utils.Fail(c, 500, err.Error())
		return
	}

	utils.Success(c, "正在更新")

}

// GetSavedMod 获取保存的模版
// @Summary      获取保存的模版列表
// @Description  返回系统中所有已保存的批量操作模版
// @Tags         templates
// @Produce      json
// @Success      200  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /templates [get]
func GetSavedMod(c *gin.Context) {
	data, err := service.GetAllSavedMod()
	if err != nil {
		logs.Logger.Error("[GetSavedMod] Failed", zap.Error(err))
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, data)
}

// SubmitSaved 保存模版
// @Summary      保存新模版
// @Description  将当前的批量操作保存为模版
// @Tags         templates
// @Accept       json
// @Produce      json
// @Param        request  body      dto.SavedOPRequest  true  "保存模版请求"
// @Success      200      {object}  utils.Response
// @Failure      400      {object}  utils.Response
// @Failure      500      {object}  utils.Response
// @Router       /templates [post]
func SubmitSaved(c *gin.Context) {
	req := &dto.SavedOPRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		utils.BindingParmFail(c, req, err)
		return
	}
	logs.Logger.Info("[SubmitSaved]", zap.Any("request", *req))
	user := c.RemoteIP()
	err := service.SaveBatchOperation(*req, user)
	if err != nil {
		logs.Logger.Error("[SubMitSaved] Failed", zap.Any("reqdata", *req), zap.Error(err))
		utils.Fail(c, 500, "保存失败")
		return
	}
	utils.Success(c, "保存成功")
}

// DelSaved 删除模版
// @Summary      删除模版
// @Description  根据 ID 删除已保存的模版
// @Tags         templates
// @Produce      json
// @Param        id   path      string  true  "模版 ID"
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /templates/{id} [delete]
func DelSaved(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.Fail(c, 400, "Missing template id")
		return
	}
	err := service.DelBatchOperation(id)
	if err != nil {
		logs.Logger.Error("[DelSaved] Failed", zap.String("Id", id), zap.Error(err))
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, "删除成功")
	logs.Logger.Info("[DelSaved] 删除成功", zap.String("Id", id))
}

// LoadSaved 加载模版并执行
// @Summary      加载并执行模版
// @Description  加载模版并启动一个异步批量修改任务
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoadOPRequest  true  "加载模版请求"
// @Success      200      {object}  utils.Response
// @Failure      400      {object}  utils.Response
// @Failure      500      {object}  utils.Response
// @Router       /tasks [post]
func LoadSaved(c *gin.Context) {
	req := &dto.LoadOPRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		utils.BindingParmFail(c, req, err)
		return
	}
	if err := service.LoadBatchOperation(*req); err != nil {
		logs.Logger.Error("[LoadSaved] Failed", zap.String("server", req.Server), zap.String("_id", req.Id), zap.String("taskId", req.TaskId), zap.Error(err))
		utils.Fail(c, 500, fmt.Sprintf("加载模版失败%s", err.Error()))
		return
	}
	utils.Success(c, "正在加载模版修改")
}

// FilesUpdate 系统文件更新
// @Summary      系统文件更新
// @Description  手动触发 SVN 更新同步系统文件
// @Tags         system
// @Produce      json
// @Success      200  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /system/update [post]
func FilesUpdate(c *gin.Context) {
	if err := utils.SvnUpdate(config.GlobalConfig.Excel.RootPath); err != nil {
		logs.Logger.Error("[FilesUpdate] failed", zap.Error(err))
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, "更新成功")
}

// GetTaskStatus 获取任务状态
// @Summary      获取任务执行状态
// @Description  根据任务 ID 获取异步任务的当前执行状态
// @Tags         tasks
// @Produce      json
// @Param        id   path      string  true  "任务 ID"
// @Success      200  {object}  utils.Response
// @Success      100  {object}  utils.Response "正在运行"
// @Failure      400  {object}  utils.Response
// @Failure      402  {object}  utils.Response "任务失败"
// @Router       /tasks/{id}/status [get]
func GetTaskStatus(c *gin.Context) {
	taksId := c.Param("id")
	if taksId == "" {
		logs.Logger.Info("[GetTaskStatus] 上传参数失败, 没有上传参数id")
		utils.Fail(c, 400, "没有上传参数id")
		return
	}
	flag, err := service.GetTaskStatus(taksId)
	if flag {
		utils.Success(c, "更新成功")
		// 删除任务
		service.DelTask(taksId)
	} else {
		if err != "" {
			c.JSON(402, gin.H{
				"code": 402,
				"data": "",
				"msg":  err,
			})
			// 删除任务
			service.DelTask(taksId)

		} else {
			c.JSON(200, gin.H{
				"code": 100,
				"data": "",
				"msg":  "正在运行",
			})
		}

	}

}

// GetHistory 获取执行的历史记录
// @Summary     获取执行的历史记录列表
// @Description  返回最近20 次的历史记录
// @Tags         history
// @Produce      json
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Router       /history [get]
func GetHistory(c *gin.Context) {
	hlist, err := service.GetHistory()
	if err != nil {
		utils.Fail(c, 401, fmt.Sprintf("获取历史纪律失败%s", err.Error()))
		return
	}
	utils.Success(c, hlist)
}

// DelHistory 删除历史记录
// @Summary      删除历史
// @Description  根据 ID 删除已存在的历史记录
// @Tags         history
// @Produce      json
// @Param        id   path      string  true  "历史记录 ID"
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /history/{id} [delete]
func DelHistory(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.Fail(c, 400, "Missing template id")
		return
	}
	err := service.DelHistory(id)
	if err != nil {
		logs.Logger.Error("[DelSaved] Failed", zap.String("Id", id), zap.Error(err))
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, "删除成功")
	logs.Logger.Info("[DelSaved] 删除成功", zap.String("Id", id))
}
