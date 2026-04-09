package dto

import "modexcel/internal/model/entity"

// 统一返回结构体
type Response[T any] struct {
	Code int    `json:"code"`           // 状态码，0=成功
	Msg  string `json:"msg"`            // 提示信息
	Data T      `json:"data,omitempty"` // 数据泛型
}

// 返回所有的excel表
type ExcelNames struct {
	Names []string `json:"names"`
	Total int      `json:"total"`
}

type RemoteServer struct {
	List  []string `json:"list"`
	Total int      `json:"total"`
}

// 批量操作历史返回
type OperationHistory struct {
	ID    string                 `bson:"_id" json:"id"`
	Files []entity.FileOperation `bson:"files" json:"files"`
	Des   string                 `bson:"des" json:"des"`
}

// 分页数据返回泛型
type PageData[T any] struct {
	List  []T   `json:"list"`
	Total int64 `json:"total"`
}

type FileContent struct {
	FileName string         `json:"file_name"`
	Sheets   []SheetContent `json:"sheets"`
}

type SheetContent struct {
	SheetName string              `json:"sheet_name"`
	Headers   []string            `json:"headers"`
	Rows      []map[string]string `json:"rows"`
}
