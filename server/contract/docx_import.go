package contract

import (
	"io"
	"net/http"

	"smallgo/server/response"

	"github.com/gin-gonic/gin"
)

// handleImportDocx 接收上传的 .docx，解析成可编辑的正文 HTML 返回给前端。
//
// 只做解析，不落盘：前端拿到 content 后填进模板编辑器，用户再自行保存为模板。
// 上传体积上限 10MB（docxMaxBytes），超了直接拒绝，避免把接口当网盘。
func handleImportDocx() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, docxMaxBytes+(1<<20))

		fileHeader, err := c.FormFile("file")
		if err != nil {
			response.ErrorBadRequest(c, "请选择要导入的 docx 文件")
			return
		}
		if fileHeader.Size > docxMaxBytes {
			response.ErrorBadRequest(c, "文件过大（上限 10MB）")
			return
		}

		src, err := fileHeader.Open()
		if err != nil {
			response.ErrorBadRequest(c, "读取文件失败")
			return
		}
		defer src.Close()

		data, err := io.ReadAll(src)
		if err != nil {
			response.ErrorBadRequest(c, "读取文件失败")
			return
		}

		content, err := ParseDocx(data)
		if err != nil {
			response.ErrorBadRequest(c, err.Error())
			return
		}

		response.Success(c, gin.H{"content": content})
	}
}
