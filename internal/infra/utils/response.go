package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Response 统一响应结构
type Response struct {
	Code int         `json:"code" example:"0"`
	Msg  string      `json:"msg" example:"success"`
	Data interface{} `json:"data"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code: 0,
		Data: data,
		Msg:  "success",
	})
}

func Fail(c *gin.Context, code int, msg string) {
	c.JSON(400, Response{
		Code: code,
		Msg:  msg,
	})
}

func BindingParmFail(c *gin.Context, v Validator, err error) {
	c.JSON(400, Response{
		Code: 400,
		Msg:  GetErrorMsg(v, err),
	})
}

// 验证接口，实现的函数函数
type Validator interface {
	GetMessages() map[string]string
}

func GetErrorMsg(va Validator, err error) string {

	if _, isValidatorErrors := err.(validator.ValidationErrors); isValidatorErrors {
		for _, v := range err.(validator.ValidationErrors) {
			if message, exit := va.GetMessages()[v.Field()+"."+v.Tag()]; exit {
				return message
			}
			return v.Error()
		}
	}
	return "Parameter error"
}
