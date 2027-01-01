package contract

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"smallgo/server/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// docxExportContentType docx 文件的 MIME 类型。
const docxExportContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

// handleExportContractDocx 把合同导出成 Word 文档（GitHub issue#1 的后续需求）。
//
// 导出内容取合同的 rendered 快照——与「打印 / PDF」看到的是同一份渲染结果，
// 两条出口的正文不会不一致；老数据 rendered 为空时按填写值现算一份，免得导出空文档。
func handleExportContractDocx(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}

		var contract Contract
		if err := db.Where("id = ? AND user_id = ?", id, currentUserID(c)).First(&contract).Error; err != nil {
			response.ErrorNotFound(c, "合同不存在")
			return
		}

		rendered := contract.Rendered
		if strings.TrimSpace(rendered) == "" {
			fields, _ := parseFields(contract.Fields)
			values := map[string]string{}
			if contract.Values != "" {
				_ = json.Unmarshal([]byte(contract.Values), &values)
			}
			rendered = RenderContent(contract.Content, fields, values)
		}

		data, err := ExportDocx(rendered, contract.Title)
		if err != nil {
			response.ErrorInternal(c, "生成 Word 文档失败")
			return
		}

		name := safeDocxFileName(contract.Title)
		// filename 给只认 ASCII 的老客户端兜底，filename* 才是中文文件名的正路。
		c.Header("Content-Disposition",
			`attachment; filename="contract.docx"; filename*=UTF-8''`+url.PathEscape(name+".docx"))
		c.Data(http.StatusOK, docxExportContentType, data)
	}
}

// safeDocxFileName 把合同标题变成安全的文件名：去掉各平台非法字符（/ \ : * ? " < > |），
// 丢掉控制字符，空标题与超长标题兜底。
func safeDocxFileName(title string) string {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return -1
		}
		if r < 0x20 {
			return -1
		}
		return r
	}, title)
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "合同"
	}
	if runes := []rune(cleaned); len(runes) > 60 {
		cleaned = string(runes[:60])
	}
	return cleaned
}
