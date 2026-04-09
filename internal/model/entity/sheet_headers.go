package entity

import "go.mongodb.org/mongo-driver/bson/primitive"
import "errors"

type FileSheetHeaders struct {
	ID        primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	FileName  string                 `bson:"file_name"`
	Sheets    map[string]SheetHeader `bson:"sheets"`
	UpdatedAt int64                  `bson:"updated_at"`
}

type SheetHeader struct {
	Headers     []string       `bson:"headers"`
	HeaderIndex map[string]int `bson:"header_index"`
	//RowIndex    map[string]int `bson:"row_index"`
}

func (sh *SheetHeader) GetHeaderIndex(headers string) (int, error) {
	if _, ok := sh.HeaderIndex[headers]; !ok {
		return 0, errors.New("header not found")
	}
	return sh.HeaderIndex[headers], nil
}
