package service

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"golang.org/x/net/context"

	"modexcel/config"
	"modexcel/internal/infra/queue"
	"modexcel/internal/infra/utils"
	"modexcel/internal/model/dto"
	"modexcel/internal/model/entity"
	"modexcel/logs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type Service struct {
	dao       ExcelDao
	taskRepo  entity.TaskRepo
	filLock   FileLock
	taskQueue *queue.Queue
	connPoll  *utils.ConnsPoll
}

type ExcelDao interface {
	InsertBatchOperation(op *entity.ExcelBatchOperation) error
	DeleteBatchOperation(id string) error
	UpdateBatchOperation(id string, op *entity.ExcelBatchOperation) error
	GetAllBatchOperations() ([]*dto.OperationHistory, error)
	FindOneBatchOperations(id string) (*entity.ExcelBatchOperation, error)
	InsertHistory(ctx context.Context, hist *entity.ExcelBatchOperationHist) error
	GetHistory(ctx context.Context) ([]*entity.ExcelBatchOperationHist, error)
	DeleteHistory(id string) error
}

type FileLock interface {
	TryLock(string, string) bool
	ForceUnLock(string)
	Lock(string, string)
	UnLock(string) error
}

var s *Service

func InitService(d ExcelDao, tR entity.TaskRepo, l FileLock, q *queue.Queue, connPoll *utils.ConnsPoll) {
	s = &Service{
		d,
		tR,
		l,
		q,
		connPoll,
	}
}

func GetAllExcelNames() (*dto.ExcelNames, error) {
	entries, err := os.ReadDir(config.GlobalConfig.Excel.RootPath)
	if err != nil {
		return nil, err
	}
	var xlsxFiles []string
	for _, entry := range entries {
		// 跳过目录，只处理文件
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".xlsx") {
			xlsxFiles = append(xlsxFiles, entry.Name())
		}

	}
	return &dto.ExcelNames{Names: xlsxFiles, Total: len(xlsxFiles)}, nil
}

// 获取指定文件的内容
func GetExcelFileByName(name string) (*dto.FileContent, error) {
	absPath := filepath.Join(config.GlobalConfig.Excel.RootPath, name)
	f, err := excelize.OpenFile(absPath)
	if err != nil {
		return nil, err
	}
	var fileContent dto.FileContent
	fileContent.FileName = name
	sheetFiles := f.GetSheetList()
	fileContent.Sheets = make([]dto.SheetContent, 0, len(sheetFiles))
	for _, sheetName := range sheetFiles {
		var resultRows []map[string]string
		rows, _ := f.GetRows(sheetName)
		// 空文件直接跳过
		if len(rows) == 0 {
			continue
		}
		headers := rows[0]
		for i := 1; i < len(rows); i++ {
			rowMap := make(map[string]string)
			for j, header := range headers {
				if j < len(rows[i]) {
					rowMap[header] = rows[i][j]
				} else {
					rowMap[header] = ""
				}
			}
			resultRows = append(resultRows, rowMap)
		}
		fileContent.Sheets = append(fileContent.Sheets, dto.SheetContent{
			SheetName: sheetName,
			Headers:   headers,
			Rows:      resultRows,
		})
	}
	return &fileContent, nil
}

// 批量修改Excel文件
func BatchUpExcel(r dto.BatchUpdateRequest, tempDir string) (bool, error) {
	if !s.filLock.TryLock(r.Server, "") {
		return false, fmt.Errorf("server：%s上的配置表正在被更改，请等待一段时间", r.Server)
	}
	defer func() {
		if err := s.filLock.UnLock(r.Server); err != nil {
			logs.Logger.Error("unLock failed", zap.String("resource", r.Server), zap.Error(err))
		}
	}()
	if err := PrepareTempDir(tempDir); err != nil {
		return false, err
	}
	var flag bool = false
	for _, upFile := range r.Files {
		// 打开文件
		absPath := path.Join(config.GlobalConfig.Excel.RootPath, upFile.FileName)
		f, err := excelize.OpenFile(absPath)
		if err != nil {
			return false, fmt.Errorf("[service]打开文件失败, fileName:%s, err:%s", upFile.FileName, err.Error())
		}
		for _, upSheet := range upFile.Sheets {
			if ok, err := UpdateSheet(f, upSheet); err != nil {
				return flag, err
			} else {
				if !flag && ok {
					// 已经修改了文件
					flag = ok
				}
			}
		}
		if flag {
			f.SaveAs(path.Join(tempDir, "data", upFile.FileName))
		}

		f.Close()
	}

	return flag, nil
}

// 异步批量修改Excel文件
func AsyncBatchUpExcel(r dto.BatchUpdateRequest, tempDir, remoteDir string) error {
	logs.Logger.Info("[AsyncBatchUpExcel]", zap.Any("BatchUpdatedRequest", r))
	task := &entity.Task{TaskId: r.TaskId, Status: entity.TaskStatusPending}
	s.taskRepo.InsertTask(context.Background(), task)
	fn := func(id string, ctx context.Context) error {
		if err := s.taskRepo.UpStatus(ctx, r.TaskId, entity.TaskStatusRunning); err != nil {
			return err
		}

		c := make(chan error, 1)
		go func() {
			_, err := BatchUpExcel(r, tempDir)
			c <- err
		}()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-c:
			return err
		}
	}
	cb := func(err error) {
		// 修改失败
		h := new(entity.ExcelBatchOperationHist)
		h.Files = r.Files
		if err != nil {
			h.Des = "Failed"
			logs.Logger.Error("AsyncBatchUpExcel failed", zap.Error(err))
			s.taskRepo.UpStatus(context.Background(), r.TaskId, entity.TaskStatusFailed)
			s.taskRepo.UpError(context.Background(), r.TaskId, err.Error())
			s.dao.InsertHistory(context.Background(), h)
			return
		}
		// 传递失败
		if err1 := RemoteSwap(r.Server, tempDir, remoteDir); err1 != nil {
			h.Des = "Failed"
			logs.Logger.Error("AsyncBatchUpExcel failed", zap.Error(err1))
			s.taskRepo.UpStatus(context.Background(), r.TaskId, entity.TaskStatusFailed)
			s.taskRepo.UpError(context.Background(), r.TaskId, err1.Error())
			s.dao.InsertHistory(context.Background(), h)
			return
		}
		h.Des = "Success"
		s.taskRepo.UpStatus(context.Background(), r.TaskId, entity.TaskStatusCompleted)
		s.dao.InsertHistory(context.Background(), h)
	}
	opts := []queue.TaskOption{queue.WithTimeout(2 * time.Minute), queue.WithCallback(cb), queue.WithContext(context.Background())}
	qTask := queue.NewTask(r.TaskId, fn, opts...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.taskQueue.Submit(ctx, qTask); err != nil {
		return err
	}
	return nil
}

func GetTaskId() string {
	taskId := utils.GenerateTaskId()
	return taskId
}

func GetTaskStatus(taskId string) (bool, string) {
	t, err := s.taskRepo.FindTask(context.Background(), taskId)
	fmt.Println(t)
	if err != nil {
		return false, err.Error()
	}
	switch t.Status {
	case entity.TaskStatusCompleted:
		return true, t.Err
	default:
		return false, t.Err
	}
}

func DelTask(taskId string) error {
	return s.taskRepo.DeleteTask(context.Background(), taskId)
}

// UpdateSheet 修改单个表
func UpdateSheet(f *excelize.File, r entity.SheetOperation) (bool, error) {
	//// 打开文件
	//absPath := path.Join(config.GlobalConfig.Excel.RootPath, fileName)
	//f, err := excelize.OpenFile(absPath)
	//if err != nil {
	//	return false, fmt.Errorf("[service]打开文件失败, fileName:%s, err:%s", fileName, err.Error())
	//}
	//defer f.Close()
	for _, upCell := range r.Cells {
		if err := UpCell(f, r.SheetName, upCell); err != nil {
			return false, fmt.Errorf("[service] 修改文件失败， fileName:%s, sheetName:%s, err:%s", f.Path, r.SheetName, err.Error())
		}

	}
	return true, nil
}

// UpCell 修改cell
func UpCell(f *excelize.File, sheetName string, r entity.CellOperation) error {
	// 流式读取
	rows, err := f.Rows(sheetName)
	if err != nil {
		return err
	}
	if rows.Next() {
		headers, _ := rows.Columns()
		for idx, h := range headers {
			if h == r.ModField {
				if idx != r.ColID {
					return fmt.Errorf("字段的列数不一致，需要更新配表，up_col:%d, real_col:%d", r.ColID, idx)
				}
				break
			}
		}
	}
	fmt.Println(r)
	cell, _ := excelize.CoordinatesToCellName(r.ColID+1, r.RowID+1)
	val, err := f.GetCellValue(sheetName, cell)
	if err != nil {
		return err
	}
	if val != r.OldData {
		return fmt.Errorf("字段初始值不一样需要更新配表, up_value:%s, real:value:%s", r.OldData, val)
	}
	f.SetCellValue(sheetName, cell, r.Data)
	return nil
}

// PrepareTempDir 初始化历史目录
func PrepareTempDir(dir string) error {
	// 判断目录是否存在
	_, err := os.Stat(dir)
	if err == nil {
		// 目录存在，清空内容
		err = os.RemoveAll(dir)
		if err != nil {
			return fmt.Errorf("清空目录失败: %w", err)
		}
	}

	// 创建主目录
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return fmt.Errorf("创建主目录失败: %w", err)
	}

	// 创建子目录 data 和 bytes
	subDirs := []string{"data", "bytes"}
	for _, sub := range subDirs {
		subPath := filepath.Join(dir, sub)
		err = os.MkdirAll(subPath, 0755)
		if err != nil {
			return fmt.Errorf("创建子目录 %s 失败: %w", sub, err)
		}
	}

	return nil
}

func GetAllSavedMod() ([]*dto.OperationHistory, error) {
	return s.dao.GetAllBatchOperations()
}

func SaveBatchOperation(saveOp dto.SavedOPRequest, user string) error {
	// 转化成mongo结构体
	mop := &entity.ExcelBatchOperation{
		Des:   saveOp.Des,
		Files: saveOp.Operations,
		User:  user,
	}
	return s.dao.InsertBatchOperation(mop)
}

func DelBatchOperation(id string) error {
	return s.dao.DeleteBatchOperation(id)
}

func LoadBatchOperation(LoadOP dto.LoadOPRequest) error {
	cursor, err := s.dao.FindOneBatchOperations(LoadOP.Id)
	if err != nil {
		return fmt.Errorf("查找数据失败，_id:%s, err:%s", LoadOP.Id, err.Error())
	}
	data := dto.BatchUpdateRequest{
		Server: LoadOP.Server,
		Files:  cursor.Files,
		TaskId: LoadOP.TaskId,
	}
	tempdir := path.Join(config.GlobalConfig.Excel.TempPath, LoadOP.Server)
	err = AsyncBatchUpExcel(data, tempdir, config.GlobalConfig.Excel.RemotePath)
	if err != nil {
		return fmt.Errorf("[LoadbatuchOperation] Failed, err:%s", err.Error())
	}
	return nil
}

func RemoteSwap(host, localDir, remotePath string) error {
	conn, err := s.connPoll.GetConn(host)
	if err != nil {
		return fmt.Errorf("[RemoteSwap] Failed, err:%w", err)
	}

	rootDir := path.Join(localDir, "data") + "/"
	byteDir := path.Join(localDir, "bytes") + "/"
	if err := utils.GenerateBytes(rootDir, byteDir); err != nil {
		return fmt.Errorf("[RemoteSwap]生成 bytes文件失败，%w", err)
	}
	// todo 后续改为将bytes传输
	dir := rootDir
	entrys, _ := os.ReadDir(dir)

	for _, entry := range entrys {
		// 判断文件大小是否=0， =0 报错
		loFPath := path.Join(dir, entry.Name())
		info, _ := os.Stat(loFPath)
		if info.Size() == 0 {
			return fmt.Errorf("[RemoteSwap]生成bytes文件大小=0，%s", entry.Name())
		}
	}
	for _, entry := range entrys {
		loFPath := path.Join(dir, entry.Name())
		reFPath := path.Join(remotePath, entry.Name())
		if err := conn.SftpClient.UploadFile(loFPath, reFPath); err != nil {
			return fmt.Errorf("[RemoteSwap] Failed, err:%w", err)
		}
	}

	// todo 给远程服务器重启配置
	//cmdline := ""
	output, err := conn.SftpClient.ExecReloadConfig()
	if err != nil {
		return err
	}
	logs.Logger.Info("[RemoteSwap] 重读配置：", zap.String("reload", output))
	return nil
}

func GetAllServer() (*config.ServerList, error) {
	serverList, err := config.GetServerList()
	if err != nil {
		return nil, err
	}
	return serverList, nil
}

// UpAllServer 更新SerVerList
func UpAllServer(serverList *config.ServerList) error {
	return config.UpdateAllServer(serverList)
}

// GetHistory
func GetHistory() ([]*entity.ExcelBatchOperationHist, error) {
	return s.dao.GetHistory(context.Background())
}

// DelHistory 删除历史记录
func DelHistory(id string) error {
	return s.dao.DeleteHistory(id)
}

// InsertHistory 插入历史记录
func InsertHistory(op *dto.BatchUpdateRequest) error {
	h := entity.ExcelBatchOperationHist{
		Files: op.Files,
	}
	return s.dao.InsertHistory(context.Background(), &h)
}
