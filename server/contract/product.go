package contract

import (
	"strconv"
	"strings"
	"time"

	"smallgo/server/audit"
	"smallgo/server/response"
	"smallgo/server/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Product 产品库：把常用产品的信息（名称/规格型号/生产厂家/单位/单价/备注）
// 存一次，录合同表格时选一下即可自动带入对应列（issue#1 的核心诉求）。
// 数据按 user_id 隔离。
type Product struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	Name         string    `gorm:"not null" json:"name"` // 产品名称
	Spec         string    `json:"spec"`                 // 规格型号
	Manufacturer string    `json:"manufacturer"`         // 生产厂家
	Unit         string    `json:"unit"`                 // 单位
	Price        string    `json:"price"`                // 单价（元）
	Remark       string    `json:"remark"`               // 备注/配置
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type productPayload struct {
	Name         string `json:"name"`
	Spec         string `json:"spec"`
	Manufacturer string `json:"manufacturer"`
	Unit         string `json:"unit"`
	Price        string `json:"price"`
	Remark       string `json:"remark"`
}

// handleListProducts 分页返回产品库列表，支持关键字筛选。
func handleListProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page := utils.Atoi(c.Query("page"), 1)
		pageSize := utils.Atoi(c.Query("pageSize"), 20)
		keyword := strings.TrimSpace(c.Query("keyword"))
		uid := currentUserID(c)

		query := db.Model(&Product{}).Where("user_id = ?", uid)
		if keyword != "" {
			like := "%" + keyword + "%"
			query = query.Where("name LIKE ? OR spec LIKE ? OR manufacturer LIKE ?", like, like, like)
		}

		var total int64
		if err := query.Count(&total).Error; err != nil {
			response.ErrorInternal(c, "查询产品失败")
			return
		}

		var items []Product
		if err := query.
			Order("id DESC").
			Offset(utils.Offset(page, pageSize)).
			Limit(pageSize).
			Find(&items).Error; err != nil {
			response.ErrorInternal(c, "查询产品失败")
			return
		}

		response.SuccessPage(c, items, total, page, pageSize)
	}
}

func handleCreateProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req productPayload
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "产品名称不能为空")
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			response.ErrorBadRequest(c, "产品名称不能为空")
			return
		}

		product := &Product{
			UserID:       currentUserID(c),
			Name:         name,
			Spec:         strings.TrimSpace(req.Spec),
			Manufacturer: strings.TrimSpace(req.Manufacturer),
			Unit:         strings.TrimSpace(req.Unit),
			Price:        strings.TrimSpace(req.Price),
			Remark:       strings.TrimSpace(req.Remark),
		}
		if err := db.Create(product).Error; err != nil {
			response.ErrorInternal(c, "保存产品失败")
			return
		}
		audit.Log(db, c, "contract_product_create", "contract_product", product.ID, "新增产品 "+product.Name)
		response.Success(c, product)
	}
}

func handleUpdateProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}

		var product Product
		if err := db.Where("id = ? AND user_id = ?", id, currentUserID(c)).First(&product).Error; err != nil {
			response.ErrorNotFound(c, "产品不存在")
			return
		}

		var req productPayload
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "产品名称不能为空")
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			response.ErrorBadRequest(c, "产品名称不能为空")
			return
		}

		product.Name = name
		product.Spec = strings.TrimSpace(req.Spec)
		product.Manufacturer = strings.TrimSpace(req.Manufacturer)
		product.Unit = strings.TrimSpace(req.Unit)
		product.Price = strings.TrimSpace(req.Price)
		product.Remark = strings.TrimSpace(req.Remark)

		if err := db.Save(&product).Error; err != nil {
			response.ErrorInternal(c, "保存产品失败")
			return
		}
		audit.Log(db, c, "contract_product_update", "contract_product", product.ID, "更新产品 "+product.Name)
		response.Success(c, &product)
	}
}

func handleDeleteProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}

		var product Product
		if err := db.Where("id = ? AND user_id = ?", id, currentUserID(c)).First(&product).Error; err != nil {
			response.ErrorNotFound(c, "产品不存在")
			return
		}
		if err := db.Delete(&product).Error; err != nil {
			response.ErrorInternal(c, "删除产品失败")
			return
		}
		audit.Log(db, c, "contract_product_delete", "contract_product", product.ID, "删除产品 "+product.Name)
		response.Success(c, nil)
	}
}
