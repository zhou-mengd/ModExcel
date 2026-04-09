package dto

import "modexcel/internal/model/entity"

// 获取 excel文件内容 请求
type GetSheetRequest struct {
	FileName string `form:"file_name" binding:"required"`
}

func (r *GetSheetRequest) GetMessages() map[string]string {
	var m = map[string]string{
		"file_name.required": "没有上传file_name",
	}
	return m
}

//// 修改文件请求
//type UpdateCellRequest struct {
//	RowId       int    `json:"row_id" binding:"required"`
//	ColId       int    `json:"col_id" binding:"required"`
//	ModField    string `json:"mod_field" binding:"required"`
//	OriginValue string `json:"origin_value" binding:"required"`
//	NewValue    string `json:"new_value" binding:"required"`
//}
//
//// 修改sheet请求
//type UpdateSheetRequest struct {
//	SheetName string              `json:"sheet_name" binding:"required"`
//	SheetOP   []UpdateCellRequest `json:"sheet_op" binding:"required"`
//}
//
//// 修改文件请求
//type UpdateFileRequest struct {
//	FileName string               `json:"file_name" binding:"required"`
//	SheetOPS []UpdateSheetRequest `json:"sheet_ops" binding:"required"`
//}

// 批量修改请求
type BatchUpdateRequest struct {
	//Operations []UpdateFileRequest    `json:"operations" binding:"required"`
	Server string                 `form:"server" json:"server" binding:"required"`
	Files  []entity.FileOperation `form:"files" json:"files" binding:"required"`
	TaskId string                 `form:"task_id" json:"task_id" binding:"required"`
}

func (r *BatchUpdateRequest) GetMessages() map[string]string {
	var m = map[string]string{
		"files.required":   "没有上传files参数",
		"server.required":  "没有上海上传服务器",
		"task_id.required": "没有配置taskId",
	}
	return m
}

// 保存修改模版
type SavedOPRequest struct {
	Des        string                 `form:"des" json:"des" binding:"required"`
	Operations []entity.FileOperation `form:"operations" json:"operations" binding:"required"`
}

func (r *SavedOPRequest) GetMessages() map[string]string {
	var m = map[string]string{
		"des.required":        "没有上传描述参数",
		"operations.required": "没有上传operation",
	}
	return m
}

// 加载保存模版
type LoadOPRequest struct {
	Id     string `form:"id" json:"id" binding:"required"`
	Server string `form:"server" json:"server" binding:"required"`
	TaskId string `form:"task_id" json:"task_id" binding:"required"`
}

func (r *LoadOPRequest) GetMessages() map[string]string {
	var m = map[string]string{
		"id.required":      "没有上传id",
		"server.required":  "没有指定server",
		"task_id.required": "没有配置taskId",
	}
	return m
}
