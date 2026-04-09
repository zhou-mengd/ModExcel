package application

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
	"modexcel/internal/model/dto"
	"modexcel/internal/model/entity"
)

func TestButchUpCell(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.Default()
	router.POST("/butch-up-cell", ButchUpCell)

	// 准备测试数据
	updateReq := dto.BatchUpdateRequest{
		Server: "test_server",
		TaskId: "test_task_id",
		Files: []entity.FileOperation{
			{
				FileName: "test.xlsx",
				Sheets: []entity.SheetOperation{
					{
						SheetName: "Sheet1",
						Cells: []entity.CellOperation{
							{
								RowID:    1,
								ColID:    1,
								ModField: "Header1",
								OldData:  "old_value",
								Data:     "new_value",
							},
						},
					},
				},
			},
		},
	}

	jsonData, _ := json.Marshal(updateReq)

	req, _ := http.NewRequest(http.MethodPost, "/butch-up-cell", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "正在更新", response["data"])
}
