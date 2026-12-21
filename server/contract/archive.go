package contract

// 合同档案：面向「已经签好的合同」的录入与归档。与「我的合同」（从模板生成）
// 相互独立：档案只记录关键信息并可上传签署扫描件，供日后查找、对账与续签。
// 扫描件内容直接存 SQLite BLOB，随现有数据库备份/恢复一起搬运，不产生
// 额外的文件目录，改坏一台机器也不会丢附件。

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"smallgo/server/audit"
	"smallgo/server/response"
	"smallgo/server/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 合同档案状态：履行中 / 已完成 / 已终止。
const (
	ArchiveStatusActive     = "active"
	ArchiveStatusCompleted  = "completed"
	ArchiveStatusTerminated = "terminated"
)

// 附件限制：单个不超过 20MB（与框架上传一致），每个档案最多 20 个。
const (
	archiveMaxFileSize = 20 << 20
	archiveMaxFiles    = 20
)

// 文本字段长度上限（按字符，不是字节）。
const (
	archiveTitleMax        = 200
	archiveNumberMax       = 100
	archiveCategoryMax     = 100
	archiveCounterpartyMax = 200
	archiveRemarkMax       = 2000
)

// archiveAmountMaxCents 防止金额溢出与前端 Number 精度丢失（约 10 万亿元）。
const archiveAmountMaxCents int64 = 999_999_999_999_99

// ContractArchive 一份已签合同档案。合同金额以「分」存整数，避免浮点误差。
type ContractArchive struct {
	ID               uint       `gorm:"primarykey" json:"id"`
	UserID           uint       `gorm:"index;not null" json:"user_id"`
	Title            string     `gorm:"not null" json:"title"`
	Number           string     `gorm:"index;default:''" json:"number"`   // 合同编号
	Category         string     `gorm:"index;default:''" json:"category"` // 合同类型（自由文本）
	Counterparty     string     `json:"counterparty"`                     // 相对方
	AmountCents      *int64     `json:"amount_cents"`                     // 合同金额（分）
	SignDate         *time.Time `json:"sign_date"`
	ExpireDate       *time.Time `json:"expire_date"`
	Status           string     `gorm:"index;default:active" json:"status"`
	Remark           string     `json:"remark"`
	SourceContractID *uint      `json:"source_contract_id"` // 由哪份已生成合同转入
	CreatedAt        time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// ContractArchiveFile 档案附件。Data 是文件原文（SQLite BLOB），JSON 永不外泄。
type ContractArchiveFile struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	ArchiveID uint      `gorm:"index;not null" json:"archive_id"`
	UserID    uint      `gorm:"index;not null" json:"-"`
	Name      string    `gorm:"not null" json:"name"`
	MimeType  string    `json:"mime_type"`
	Size      int64     `json:"size"`
	Data      []byte    `gorm:"type:blob" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// archiveFileMeta 附件元信息（不含文件内容）。
type archiveFileMeta struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	MimeType  string    `json:"mime_type"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

// archiveSummary 列表条目：档案字段 + file_count（列表不返回 files 明细）。
type archiveSummary struct {
	ContractArchive
	FileCount int64 `json:"file_count"`
}

// archiveDetail 档案详情：额外带附件元信息列表。
type archiveDetail struct {
	ContractArchive
	FileCount int64             `json:"file_count"`
	Files     []archiveFileMeta `json:"files"`
}

// archivePayload 新增/编辑共用提交体。SignDate/ExpireDate 为 nil 表示清空日期；
// SourceContractID 为 nil 或 0 表示不关联来源合同。
type archivePayload struct {
	Title            string  `json:"title"`
	Number           string  `json:"number"`
	Category         string  `json:"category"`
	Counterparty     string  `json:"counterparty"`
	AmountCents      *int64  `json:"amount_cents"`
	SignDate         *string `json:"sign_date"`
	ExpireDate       *string `json:"expire_date"`
	Status           string  `json:"status"`
	Remark           string  `json:"remark"`
	SourceContractID *uint   `json:"source_contract_id"`
}

func validArchiveStatus(status string) bool {
	switch status {
	case ArchiveStatusActive, ArchiveStatusCompleted, ArchiveStatusTerminated:
		return true
	}
	return false
}

// validateArchivePayload 校验提交体并返回要写入的日期；msg 非空表示用户可见错误。
func validateArchivePayload(db *gorm.DB, uid uint, p archivePayload) (msg string, signDate, expireDate *time.Time) {
	title := strings.TrimSpace(p.Title)
	if title == "" {
		return "合同名称不能为空", nil, nil
	}
	if utf8.RuneCountInString(title) > archiveTitleMax {
		return "合同名称过长", nil, nil
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Number)) > archiveNumberMax {
		return "合同编号过长", nil, nil
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Category)) > archiveCategoryMax {
		return "合同类型过长", nil, nil
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Counterparty)) > archiveCounterpartyMax {
		return "相对方名称过长", nil, nil
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Remark)) > archiveRemarkMax {
		return "备注过长", nil, nil
	}
	if p.AmountCents != nil {
		if *p.AmountCents < 0 {
			return "合同金额不能为负数", nil, nil
		}
		if *p.AmountCents > archiveAmountMaxCents {
			return "合同金额过大", nil, nil
		}
	}
	if p.SignDate != nil {
		t, err := parseDate(*p.SignDate)
		if err != nil {
			return "签订日期格式应为 YYYY-MM-DD", nil, nil
		}
		signDate = t
	}
	if p.ExpireDate != nil {
		t, err := parseDate(*p.ExpireDate)
		if err != nil {
			return "到期日期格式应为 YYYY-MM-DD", nil, nil
		}
		expireDate = t
	}
	if signDate != nil && expireDate != nil && expireDate.Before(*signDate) {
		return "到期日期不能早于签订日期", nil, nil
	}
	if st := strings.TrimSpace(p.Status); st != "" && !validArchiveStatus(st) {
		return "无效的合同档案状态", nil, nil
	}
	if p.SourceContractID != nil && *p.SourceContractID > 0 {
		var n int64
		if err := db.Model(&Contract{}).Where("id = ? AND user_id = ?", *p.SourceContractID, uid).Count(&n).Error; err != nil {
			return "校验来源合同失败", nil, nil
		}
		if n == 0 {
			return "来源合同不存在", nil, nil
		}
	}
	return "", signDate, expireDate
}

// setArchiveFields 把已校验的提交体写入档案（新建与更新共用）。
func setArchiveFields(a *ContractArchive, p archivePayload, signDate, expireDate *time.Time) {
	a.Title = strings.TrimSpace(p.Title)
	a.Number = strings.TrimSpace(p.Number)
	a.Category = strings.TrimSpace(p.Category)
	a.Counterparty = strings.TrimSpace(p.Counterparty)
	a.AmountCents = p.AmountCents
	a.SignDate = signDate
	a.ExpireDate = expireDate
	a.Status = strings.TrimSpace(p.Status)
	if a.Status == "" {
		a.Status = ArchiveStatusActive
	}
	a.Remark = strings.TrimSpace(p.Remark)
	if p.SourceContractID != nil && *p.SourceContractID > 0 {
		v := *p.SourceContractID
		a.SourceContractID = &v
	} else {
		a.SourceContractID = nil
	}
}

// archiveDetailOf 读取详情：附件按 id 升序，file_count 与 files 始终一致。
func archiveDetailOf(db *gorm.DB, a ContractArchive) (archiveDetail, error) {
	files := make([]archiveFileMeta, 0)
	if err := db.Model(&ContractArchiveFile{}).
		Select("id, name, mime_type, size, created_at").
		Where("archive_id = ? AND user_id = ?", a.ID, a.UserID).
		Order("id ASC").Scan(&files).Error; err != nil {
		return archiveDetail{}, err
	}
	return archiveDetail{ContractArchive: a, FileCount: int64(len(files)), Files: files}, nil
}

func handleListArchives(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page := utils.Atoi(c.Query("page"), 1)
		pageSize := utils.Atoi(c.Query("pageSize"), 20)
		keyword := strings.TrimSpace(c.Query("keyword"))
		status := strings.TrimSpace(c.Query("status"))
		uid := currentUserID(c)

		query := db.Model(&ContractArchive{}).Where("user_id = ?", uid)
		if status != "" {
			if !validArchiveStatus(status) {
				response.ErrorBadRequest(c, "无效的档案状态筛选")
				return
			}
			query = query.Where("status = ?", status)
		}
		if keyword != "" {
			like := "%" + keyword + "%"
			query = query.Where("title LIKE ? OR number LIKE ? OR category LIKE ? OR counterparty LIKE ? OR remark LIKE ?", like, like, like, like, like)
		}

		var total int64
		if err := query.Count(&total).Error; err != nil {
			response.ErrorInternal(c, "查询合同档案失败")
			return
		}

		rows := make([]ContractArchive, 0)
		if err := query.Order("id DESC").Offset(utils.Offset(page, pageSize)).Limit(pageSize).Find(&rows).Error; err != nil {
			response.ErrorInternal(c, "查询合同档案失败")
			return
		}

		counts := map[uint]int64{}
		if len(rows) > 0 {
			ids := make([]uint, 0, len(rows))
			for _, r := range rows {
				ids = append(ids, r.ID)
			}
			var countRows []struct {
				ArchiveID uint
				FileCount int64
			}
			if err := db.Model(&ContractArchiveFile{}).
				Select("archive_id, COUNT(*) AS file_count").
				Where("archive_id IN ?", ids).
				Group("archive_id").Scan(&countRows).Error; err != nil {
				response.ErrorInternal(c, "统计档案附件失败")
				return
			}
			for _, cr := range countRows {
				counts[cr.ArchiveID] = cr.FileCount
			}
		}

		items := make([]archiveSummary, 0, len(rows))
		for _, r := range rows {
			items = append(items, archiveSummary{ContractArchive: r, FileCount: counts[r.ID]})
		}
		response.SuccessPage(c, items, total, page, pageSize)
	}
}

func handleCreateArchive(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req archivePayload
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "请求参数不合法")
			return
		}
		uid := currentUserID(c)
		msg, signDate, expireDate := validateArchivePayload(db, uid, req)
		if msg != "" {
			response.ErrorBadRequest(c, msg)
			return
		}
		archive := ContractArchive{UserID: uid}
		setArchiveFields(&archive, req, signDate, expireDate)
		if err := db.Create(&archive).Error; err != nil {
			response.ErrorInternal(c, "保存合同档案失败")
			return
		}
		audit.Log(db, c, "contract_archive_create", "contract_archive", archive.ID, "录入合同档案 "+archive.Title)
		detail, err := archiveDetailOf(db, archive)
		if err != nil {
			response.ErrorInternal(c, "读取合同档案失败")
			return
		}
		response.Success(c, detail)
	}
}

func handleGetArchive(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}
		var archive ContractArchive
		if err := db.Where("id = ? AND user_id = ?", id, currentUserID(c)).First(&archive).Error; err != nil {
			response.ErrorNotFound(c, "合同档案不存在")
			return
		}
		detail, err := archiveDetailOf(db, archive)
		if err != nil {
			response.ErrorInternal(c, "读取合同档案失败")
			return
		}
		response.Success(c, detail)
	}
}

func handleUpdateArchive(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}
		uid := currentUserID(c)
		var archive ContractArchive
		if err := db.Where("id = ? AND user_id = ?", id, uid).First(&archive).Error; err != nil {
			response.ErrorNotFound(c, "合同档案不存在")
			return
		}
		var req archivePayload
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "请求参数不合法")
			return
		}
		msg, signDate, expireDate := validateArchivePayload(db, uid, req)
		if msg != "" {
			response.ErrorBadRequest(c, msg)
			return
		}
		setArchiveFields(&archive, req, signDate, expireDate)
		if err := db.Save(&archive).Error; err != nil {
			response.ErrorInternal(c, "保存合同档案失败")
			return
		}
		audit.Log(db, c, "contract_archive_update", "contract_archive", archive.ID, "更新合同档案 "+archive.Title)
		detail, err := archiveDetailOf(db, archive)
		if err != nil {
			response.ErrorInternal(c, "读取合同档案失败")
			return
		}
		response.Success(c, detail)
	}
}

func handleDeleteArchive(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}
		uid := currentUserID(c)
		var archive ContractArchive
		if err := db.Where("id = ? AND user_id = ?", id, uid).First(&archive).Error; err != nil {
			response.ErrorNotFound(c, "合同档案不存在")
			return
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("archive_id = ? AND user_id = ?", archive.ID, uid).Delete(&ContractArchiveFile{}).Error; err != nil {
				return err
			}
			return tx.Delete(&archive).Error
		})
		if err != nil {
			response.ErrorInternal(c, "删除合同档案失败")
			return
		}
		audit.Log(db, c, "contract_archive_delete", "contract_archive", archive.ID, "删除合同档案 "+archive.Title)
		response.Success(c, nil)
	}
}

// allowedArchiveMime 允许作为签署扫描件的类型：以 DetectContentType 探到的类型为准，
// 不信任文件名里的扩展名（把 .exe 改名成 .pdf 传不上来）。
var allowedArchiveMime = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
}

// cleanArchiveFileName 只保留文件名本身：去掉路径、控制字符，过长时保留末尾（保住扩展名）。
func cleanArchiveFileName(raw string) string {
	name := strings.TrimSpace(raw)
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" {
		name = "合同扫描件"
	}
	runes := []rune(name)
	if len(runes) > 200 {
		name = string(runes[len(runes)-200:])
	}
	return name
}

func handleUploadArchiveFile(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}
		uid := currentUserID(c)
		var archive ContractArchive
		if err := db.Where("id = ? AND user_id = ?", id, uid).First(&archive).Error; err != nil {
			response.ErrorNotFound(c, "合同档案不存在")
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, archiveMaxFileSize+(1<<20))
		file, err := c.FormFile("file")
		if err != nil {
			response.ErrorBadRequest(c, "请选择要上传的扫描件（单个不超过 20MB）")
			return
		}
		if file.Size <= 0 {
			response.ErrorBadRequest(c, "文件不能为空")
			return
		}
		if file.Size > archiveMaxFileSize {
			response.ErrorBadRequest(c, "文件过大（单个最大 20MB）")
			return
		}
		var count int64
		if err := db.Model(&ContractArchiveFile{}).Where("archive_id = ? AND user_id = ?", archive.ID, uid).Count(&count).Error; err != nil {
			response.ErrorInternal(c, "统计档案附件失败")
			return
		}
		if count >= archiveMaxFiles {
			response.ErrorBadRequest(c, fmt.Sprintf("每个档案最多保存 %d 个附件", archiveMaxFiles))
			return
		}

		src, err := file.Open()
		if err != nil {
			response.ErrorBadRequest(c, "读取文件失败")
			return
		}
		data, err := io.ReadAll(io.LimitReader(src, archiveMaxFileSize+1))
		src.Close()
		if err != nil {
			response.ErrorInternal(c, "读取文件失败")
			return
		}
		if len(data) == 0 {
			response.ErrorBadRequest(c, "文件不能为空")
			return
		}
		if len(data) > archiveMaxFileSize {
			response.ErrorBadRequest(c, "文件过大（单个最大 20MB）")
			return
		}
		mime := http.DetectContentType(data)
		if !allowedArchiveMime[mime] {
			response.ErrorBadRequest(c, "仅支持 PDF、JPG、PNG、WebP 格式的合同扫描件")
			return
		}
		rec := ContractArchiveFile{
			ArchiveID: archive.ID,
			UserID:    uid,
			Name:      cleanArchiveFileName(file.Filename),
			MimeType:  mime,
			Size:      int64(len(data)),
			Data:      data,
		}
		if err := db.Create(&rec).Error; err != nil {
			response.ErrorInternal(c, "保存扫描件失败")
			return
		}
		audit.Log(db, c, "contract_archive_file_upload", "contract_archive", archive.ID, "上传合同档案扫描件 "+rec.Name)
		response.Success(c, archiveFileMeta{ID: rec.ID, Name: rec.Name, MimeType: rec.MimeType, Size: rec.Size, CreatedAt: rec.CreatedAt})
	}
}

// archiveContentDisposition 生成兼容中文文件名的响应头（ASCII 兜底 + RFC 5987 编码）。
func archiveContentDisposition(kind, name string) string {
	ascii := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
	return fmt.Sprintf("%s; filename=\"%s\"; filename*=UTF-8''%s", kind, ascii, url.PathEscape(name))
}

func handleGetArchiveFile(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}
		fileID, err := strconv.Atoi(c.Param("fileId"))
		if err != nil || fileID <= 0 {
			response.ErrorBadRequest(c, "无效的附件 ID")
			return
		}
		var f ContractArchiveFile
		if err := db.Where("id = ? AND archive_id = ? AND user_id = ?", fileID, id, currentUserID(c)).First(&f).Error; err != nil {
			response.ErrorNotFound(c, "附件不存在")
			return
		}
		kind := "inline"
		if c.Query("download") == "1" {
			kind = "attachment"
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "private, max-age=0")
		c.Header("Content-Disposition", archiveContentDisposition(kind, f.Name))
		c.Data(http.StatusOK, f.MimeType, f.Data)
	}
}

func handleDeleteArchiveFile(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}
		fileID, err := strconv.Atoi(c.Param("fileId"))
		if err != nil || fileID <= 0 {
			response.ErrorBadRequest(c, "无效的附件 ID")
			return
		}
		res := db.Where("id = ? AND archive_id = ? AND user_id = ?", fileID, id, currentUserID(c)).Delete(&ContractArchiveFile{})
		if res.Error != nil {
			response.ErrorInternal(c, "删除附件失败")
			return
		}
		if res.RowsAffected == 0 {
			response.ErrorNotFound(c, "附件不存在")
			return
		}
		audit.Log(db, c, "contract_archive_file_delete", "contract_archive", uint(id), "删除合同档案附件")
		response.Success(c, nil)
	}
}
