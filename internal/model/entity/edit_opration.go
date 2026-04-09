package entity

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// 批量操作
type ExcelBatchOperation struct {
	ID  primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Des string             `bson:"des" json:"des"`
	// 本次批量操作涉及的文件
	Files []FileOperation `bson:"files" json:"files"`
	User  string          `bson:"user" json:"user"`
}

// 文件操作
type FileOperation struct {
	FileName string           `bson:"file_name" json:"file_name"`
	Sheets   []SheetOperation `bson:"sheets" json:"sheets"`
}

// 表操作
type SheetOperation struct {
	SheetName string          `bson:"sheet_name" json:"sheet_name"`
	Cells     []CellOperation `bson:"cells" json:"cells"`
}

// 行操作
type CellOperation struct {

	// 第一列ID
	RowID    int    `bson:"row_id" json:"row_id"`
	ColID    int    `bson:"col_id" json:"col_id"`
	ModField string `bson:"mod_field" json:"mod_field"`
	// 修改后的数据
	Data string `bson:"data" json:"data"`

	// 修改前的数据
	OldData string `bson:"old_data" json:"old_data"`
}

// ExcelBatchOperationHist 历史记录
type ExcelBatchOperationHist struct {
	ID  primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Des string             `bson:"des" json:"des"`
	// 本次批量操作涉及的文件
	Files     []FileOperation `bson:"files" json:"files"`
	User      string          `bson:"user" json:"user"`
	CreatedAt time.Time       `bson:"created_at" json:"created_at"`
}

func HistToOp(hist ExcelBatchOperationHist) ExcelBatchOperation {
	return ExcelBatchOperation{
		Des:   hist.Des,
		Files: hist.Files,
	}
}
