package controllers

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"goapiframe/database"
	"goapiframe/models"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ExampleController 控制器结构体
type ExampleController struct{}

// NewExampleController 创建 ExampleServiceController 实例
func NewExampleController() *ExampleController {
	return &ExampleController{}
}

type Data struct {
	ExID       string `json:"ex_id"`
	ExLink     string `json:"ex_link"`
	Createtime int64  `json:"createtime"`
}

func (c *ExampleController) Test(ctx *gin.Context) {
	queryParams := ctx.Request.URL.Query()
	sid := queryParams.Get("sid")
	content := queryParams.Get("content")

	if content == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	result = c.zhipuService.Glm4flash(content)
	if result["code"] == 0 {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": result["msg"]})
		return
	}

	returnAnswer := result["data"].(map[string]string)["answer"]

	// 连接数据库
	database.Connect()
	db := database.DB

	var example models.Example

	exampleErr := db.Where("sid = ?", int(sid)).First(&example).Error
	if exampleErr != nil {
		fmt.Printf("example find failed,err:%v", exampleErr)
		return
	}

	message := models.Example{
		Sid:        sid,
		Content:    content,
		CreateTime: time.Now().Unix(),
	}
	db.Save(&message)

	ctx.JSON(http.StatusOK, gin.H{
		"sid": sid,
		"answer": returnAnswer,
	})

}
