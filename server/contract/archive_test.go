package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// 一个最小的「合法」PDF 文件头：http.DetectContentType 只认前 512 字节。
var testPDF = []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<<>>\n%%EOF\n")

// 最小 PNG 文件头（签名 + IHDR 字段前段），足以让 DetectContentType 识别为 image/png。
var testPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")

func createArchiveForTest(t *testing.T, r *gin.Engine, user int, title string) map[string]interface{} {
	t.Helper()
	w, parsed := doJSON(t, r, http.MethodPost, "/api/contract/archives", user, gin.H{
		"title":        title,
		"number":       "HT-2026-001",
		"category":     "销售合同",
		"counterparty": "甲方有限公司",
		"amount_cents": 1234567,
		"sign_date":    "2026-12-01",
		"expire_date":  "2027-12-01",
		"status":       "active",
		"remark":       "盖章版",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("create archive: %d %s", w.Code, w.Body.String())
	}
	return dataMap(t, parsed)
}

func uploadArchiveFileTest(t *testing.T, r *gin.Engine, user, archiveID int, name string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/contract/archives/%d/files", archiveID), &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Test-User", fmt.Sprintf("%d", user))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func archiveFileURL(archiveID, fileID int) string {
	return fmt.Sprintf("/api/contract/archives/%d/files/%d", archiveID, fileID)
}

func TestArchiveCRUDAndFilters(t *testing.T) {
	r, _ := newTestAPI(t)
	created := createArchiveForTest(t, r, 1, "北京销售合同")
	id := int(created["id"].(float64))
	if created["title"] != "北京销售合同" || created["number"] != "HT-2026-001" {
		t.Fatalf("created archive mismatch: %v", created)
	}
	if created["amount_cents"].(float64) != 1234567 {
		t.Errorf("amount_cents = %v", created["amount_cents"])
	}
	if created["sign_date"] == nil || created["expire_date"] == nil {
		t.Errorf("dates should be set: %v", created)
	}
	if created["file_count"].(float64) != 0 {
		t.Errorf("file_count = %v, want 0", created["file_count"])
	}
	if files, ok := created["files"].([]interface{}); !ok || len(files) != 0 {
		t.Errorf("files should be an empty array: %v", created["files"])
	}

	// 列表按关键字 / 状态筛选
	_, listed := doJSON(t, r, http.MethodGet, "/api/contract/archives", 1, nil)
	data := dataMap(t, listed)
	if data["total"].(float64) != 1 {
		t.Fatalf("list total = %v", data["total"])
	}
	_, hit := doJSON(t, r, http.MethodGet, "/api/contract/archives?keyword=%E7%94%B2%E6%96%B9", 1, nil)
	if dataMap(t, hit)["total"].(float64) != 1 {
		t.Errorf("keyword search should hit counterparty")
	}
	_, miss := doJSON(t, r, http.MethodGet, "/api/contract/archives?keyword=nothing", 1, nil)
	if dataMap(t, miss)["total"].(float64) != 0 {
		t.Errorf("keyword search should miss")
	}
	_, byStatus := doJSON(t, r, http.MethodGet, "/api/contract/archives?status=completed", 1, nil)
	if dataMap(t, byStatus)["total"].(float64) != 0 {
		t.Errorf("status filter should miss")
	}
	w, _ := doJSON(t, r, http.MethodGet, "/api/contract/archives?status=bogus", 1, nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("invalid status filter code = %d, want 400", w.Code)
	}

	// 更新：状态、清空金额与日期
	w, updated := doJSON(t, r, http.MethodPut, fmt.Sprintf("/api/contract/archives/%d", id), 1, gin.H{
		"title": "北京销售合同（改）", "number": "", "status": "completed",
		"sign_date": "", "expire_date": "", "amount_cents": nil,
		"counterparty": "", "category": "", "remark": "",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("update archive: %d %s", w.Code, w.Body.String())
	}
	up := dataMap(t, updated)
	if up["status"] != "completed" || up["title"] != "北京销售合同（改）" {
		t.Errorf("update not applied: %v", up)
	}
	if up["amount_cents"] != nil || up["sign_date"] != nil || up["expire_date"] != nil {
		t.Errorf("clearing amount/dates failed: %v", up)
	}

	// 详情
	w, got := doJSON(t, r, http.MethodGet, fmt.Sprintf("/api/contract/archives/%d", id), 1, nil)
	if w.Code != http.StatusOK || dataMap(t, got)["title"] != "北京销售合同（改）" {
		t.Fatalf("get archive: %d %s", w.Code, w.Body.String())
	}

	// 删除
	w, _ = doJSON(t, r, http.MethodDelete, fmt.Sprintf("/api/contract/archives/%d", id), 1, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("delete archive: %d", w.Code)
	}
	w, _ = doJSON(t, r, http.MethodGet, fmt.Sprintf("/api/contract/archives/%d", id), 1, nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("get deleted archive code = %d, want 404", w.Code)
	}
}

func TestArchiveValidation(t *testing.T) {
	r, _ := newTestAPI(t)
	dir := t.TempDir()
	_ = dir

	cases := []struct {
		name string
		body gin.H
		want string
	}{
		{"empty title", gin.H{"title": "  "}, "合同名称不能为空"},
		{"bad sign date", gin.H{"title": "a", "sign_date": "2026/12/01"}, "签订日期格式应为 YYYY-MM-DD"},
		{"bad expire date", gin.H{"title": "a", "expire_date": "oops"}, "到期日期格式应为 YYYY-MM-DD"},
		{"expire before sign", gin.H{"title": "a", "sign_date": "2026-12-02", "expire_date": "2026-12-01"}, "到期日期不能早于签订日期"},
		{"negative amount", gin.H{"title": "a", "amount_cents": -1}, "合同金额不能为负数"},
		{"bad status", gin.H{"title": "a", "status": "bogus"}, "无效的合同档案状态"},
		{"missing source contract", gin.H{"title": "a", "source_contract_id": 9999}, "来源合同不存在"},
	}
	for _, tc := range cases {
		w, parsed := doJSON(t, r, http.MethodPost, "/api/contract/archives", 1, tc.body)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: code = %d, want 400", tc.name, w.Code)
			continue
		}
		if msg, _ := parsed["message"].(string); !strings.Contains(msg, tc.want) {
			t.Errorf("%s: message = %q, want contains %q", tc.name, msg, tc.want)
		}
	}
}

func TestArchiveIsolation(t *testing.T) {
	r, _ := newTestAPI(t)
	id := int(createArchiveForTest(t, r, 1, "甲的档案")["id"].(float64))

	_, listed := doJSON(t, r, http.MethodGet, "/api/contract/archives", 2, nil)
	if dataMap(t, listed)["total"].(float64) != 0 {
		t.Errorf("user 2 should not see user 1 archive")
	}
	w, _ := doJSON(t, r, http.MethodGet, fmt.Sprintf("/api/contract/archives/%d", id), 2, nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("user 2 get code = %d, want 404", w.Code)
	}
	w, _ = doJSON(t, r, http.MethodPut, fmt.Sprintf("/api/contract/archives/%d", id), 2, gin.H{"title": "改"})
	if w.Code != http.StatusNotFound {
		t.Errorf("user 2 update code = %d, want 404", w.Code)
	}
	w, _ = doJSON(t, r, http.MethodDelete, fmt.Sprintf("/api/contract/archives/%d", id), 2, nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("user 2 delete code = %d, want 404", w.Code)
	}
	if w := uploadArchiveFileTest(t, r, 2, id, "x.pdf", testPDF); w.Code != http.StatusNotFound {
		t.Errorf("user 2 upload code = %d, want 404", w.Code)
	}

	// 用户 1 上传附件后，用户 2 也不能读或删
	w = uploadArchiveFileTest(t, r, 1, id, "合同扫描件.pdf", testPDF)
	if w.Code != http.StatusOK {
		t.Fatalf("user 1 upload: %d %s", w.Code, w.Body.String())
	}
	fileID := int(dataMap(t, decodeJSON(t, w.Body.Bytes()))["id"].(float64))
	url := archiveFileURL(id, fileID)
	if w := testGet(t, r, url, 2); w.Code != http.StatusNotFound {
		t.Errorf("user 2 get file code = %d, want 404", w.Code)
	}
	if w := testDelete(t, r, url, 2); w.Code != http.StatusNotFound {
		t.Errorf("user 2 delete file code = %d, want 404", w.Code)
	}
}

func decodeJSON(t *testing.T, b []byte) map[string]interface{} {
	t.Helper()
	var v map[string]interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("decode json: %v (%s)", err, string(b))
	}
	return v
}

func testGet(t *testing.T, r *gin.Engine, path string, user int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("X-Test-User", fmt.Sprintf("%d", user))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func testDelete(t *testing.T, r *gin.Engine, path string, user int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	req.Header.Set("X-Test-User", fmt.Sprintf("%d", user))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestArchiveFiles(t *testing.T) {
	r, db := newTestAPI(t)
	id := int(createArchiveForTest(t, r, 1, "有扫描件的档案")["id"].(float64))

	w := uploadArchiveFileTest(t, r, 1, id, "双方盖章版.pdf", testPDF)
	if w.Code != http.StatusOK {
		t.Fatalf("upload pdf: %d %s", w.Code, w.Body.String())
	}
	meta := dataMap(t, decodeJSON(t, w.Body.Bytes()))
	if meta["name"] != "双方盖章版.pdf" || meta["mime_type"] != "application/pdf" {
		t.Errorf("upload meta = %v", meta)
	}
	fileID := int(meta["id"].(float64))

	// 详情列表包含附件且不回显文件字节
	_, got := doJSON(t, r, http.MethodGet, fmt.Sprintf("/api/contract/archives/%d", id), 1, nil)
	if strings.Contains(fmt.Sprint(got), "%PDF") {
		t.Errorf("detail JSON must not leak file bytes")
	}
	detail := dataMap(t, got)
	if detail["file_count"].(float64) != 1 || len(detail["files"].([]interface{})) != 1 {
		t.Errorf("detail files mismatch: %v", detail)
	}
	_, list := doJSON(t, r, http.MethodGet, "/api/contract/archives", 1, nil)
	items := dataMap(t, list)["items"].([]interface{})
	if items[0].(map[string]interface{})["file_count"].(float64) != 1 {
		t.Errorf("list file_count mismatch: %v", items[0])
	}

	// 读文件：内联 + 下载两种响应头、内容一致
	w = testGet(t, r, archiveFileURL(id, fileID), 1)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), testPDF) {
		t.Fatalf("get file: %d len=%d", w.Code, w.Body.Len())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("file content-type = %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "inline") {
		t.Errorf("inline content-disposition = %q", cd)
	}
	if w = testGet(t, r, archiveFileURL(id, fileID)+"?download=1", 1); !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("download content-disposition = %q", w.Header().Get("Content-Disposition"))
	}

	// PNG 可上传
	if w = uploadArchiveFileTest(t, r, 1, id, "手机拍照.png", testPNG); w.Code != http.StatusOK {
		t.Fatalf("upload png: %d %s", w.Code, w.Body.String())
	}
	// 伪装成 .pdf 的文本文件被拒
	if w = uploadArchiveFileTest(t, r, 1, id, "fake.pdf", []byte("this is not a pdf")); w.Code != http.StatusBadRequest {
		t.Errorf("fake pdf code = %d, want 400 (%s)", w.Code, w.Body.String())
	}

	// 删除单个附件
	if w = testDelete(t, r, archiveFileURL(id, fileID), 1); w.Code != http.StatusOK {
		t.Fatalf("delete file: %d %s", w.Code, w.Body.String())
	}
	if w = testGet(t, r, archiveFileURL(id, fileID), 1); w.Code != http.StatusNotFound {
		t.Errorf("deleted file still readable: %d", w.Code)
	}

	// 删除档案会一并清掉附件行
	if w = uploadArchiveFileTest(t, r, 1, id, "再次上传.pdf", testPDF); w.Code != http.StatusOK {
		t.Fatalf("upload again: %d %s", w.Code, w.Body.String())
	}
	if w = testDelete(t, r, fmt.Sprintf("/api/contract/archives/%d", id), 1); w.Code != http.StatusOK {
		t.Fatalf("delete archive: %d", w.Code)
	}
	var left int64
	db.Model(&ContractArchiveFile{}).Where("archive_id = ?", id).Count(&left)
	if left != 0 {
		t.Errorf("archive delete left %d file rows", left)
	}
}

func TestArchiveFileCountLimit(t *testing.T) {
	r, _ := newTestAPI(t)
	id := int(createArchiveForTest(t, r, 1, "很多附件的档案")["id"].(float64))
	for i := 0; i < archiveMaxFiles; i++ {
		if w := uploadArchiveFileTest(t, r, 1, id, fmt.Sprintf("p%02d.png", i), testPNG); w.Code != http.StatusOK {
			t.Fatalf("upload %d: %d %s", i, w.Code, w.Body.String())
		}
	}
	w := uploadArchiveFileTest(t, r, 1, id, "p21.png", testPNG)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "最多保存") {
		t.Errorf("21st upload = %d %s", w.Code, w.Body.String())
	}
}

func TestArchiveSourceContractLink(t *testing.T) {
	r, _ := newTestAPI(t)
	tmpl := createTemplateForTest(t, r, 1, "销售模板")
	tmplID := int(tmpl["id"].(float64))
	_, created := doJSON(t, r, http.MethodPost, "/api/contract/contracts", 1, gin.H{"template_id": tmplID, "title": "转档案的合同"})
	contractID := int(dataMap(t, created)["id"].(float64))

	w, as := doJSON(t, r, http.MethodPost, "/api/contract/archives", 1, gin.H{"title": "转入的档案", "source_contract_id": contractID})
	if w.Code != http.StatusOK {
		t.Fatalf("create archive from contract: %d %s", w.Code, w.Body.String())
	}
	archiveID := int(dataMap(t, as)["id"].(float64))
	if dataMap(t, as)["source_contract_id"].(float64) != float64(contractID) {
		t.Errorf("source_contract_id not saved: %v", as)
	}

	// 别人不能拿这个合同当来源
	w, _ = doJSON(t, r, http.MethodPost, "/api/contract/archives", 2, gin.H{"title": "越权来源", "source_contract_id": contractID})
	if w.Code != http.StatusBadRequest {
		t.Errorf("cross-user source contract code = %d, want 400", w.Code)
	}

	// 来源合同删除后，档案的来源关联自动解除（档案本身保留）
	if w = testDelete(t, r, fmt.Sprintf("/api/contract/contracts/%d", contractID), 1); w.Code != http.StatusOK {
		t.Fatalf("delete source contract: %d %s", w.Code, w.Body.String())
	}
	_, got := doJSON(t, r, http.MethodGet, fmt.Sprintf("/api/contract/archives/%d", archiveID), 1, nil)
	if dataMap(t, got)["source_contract_id"] != nil {
		t.Errorf("source_contract_id should be null after contract delete: %v", got)
	}
	if dataMap(t, got)["title"] != "转入的档案" {
		t.Errorf("archive should stay after source contract delete")
	}
}

// 附件存 SQLite BLOB，现有 .db 备份/恢复链路必须能把它原样带回来。
func TestArchiveFilesSurviveBackupRestore(t *testing.T) {
	db := newRestoreDB(t)
	dataDir := t.TempDir()
	archive := ContractArchive{UserID: 1, Title: "备份往返测试", Status: ArchiveStatusActive}
	if err := db.Create(&archive).Error; err != nil {
		t.Fatalf("seed archive: %v", err)
	}
	if err := db.Create(&ContractArchiveFile{ArchiveID: archive.ID, UserID: 1, Name: "scan.pdf", MimeType: "application/pdf", Size: int64(len(testPDF)), Data: testPDF}).Error; err != nil {
		t.Fatalf("seed archive file: %v", err)
	}
	src := makeBackup(t, db, dataDir)
	if err := verifyBackupFile(src); err != nil {
		t.Fatalf("verify backup: %v", err)
	}
	// 备份后把档案和附件全删光
	if err := db.Where("1 = 1").Delete(&ContractArchiveFile{}).Error; err != nil {
		t.Fatalf("delete files: %v", err)
	}
	if err := db.Where("1 = 1").Delete(&ContractArchive{}).Error; err != nil {
		t.Fatalf("delete archives: %v", err)
	}
	if _, _, err := restoreFromBackup(db, src); err != nil {
		t.Fatalf("restore: %v", err)
	}
	var restored ContractArchiveFile
	if err := db.First(&restored).Error; err != nil {
		t.Fatalf("query restored file: %v", err)
	}
	if !bytes.Equal(restored.Data, testPDF) || restored.Name != "scan.pdf" {
		t.Errorf("restored archive file mismatch: name=%q size=%d", restored.Name, restored.Size)
	}
	var restoredArchive ContractArchive
	if err := db.First(&restoredArchive).Error; err != nil || restoredArchive.Title != "备份往返测试" {
		t.Errorf("restored archive = %+v err=%v", restoredArchive, err)
	}
}
