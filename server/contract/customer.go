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

// Customer 客户档案：买卖双方的公司信息存一次（issue#1 反馈的优化建议），
// 填写合同时模糊查询一键带入，避免重复录入。数据按 user_id 隔离。
type Customer struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	Name        string    `gorm:"not null" json:"name"` // 公司名称
	Address     string    `json:"address"`              // 地址
	LegalPerson string    `json:"legal_person"`         // 法人名称
	Contact     string    `json:"contact"`              // 联系人
	Phone       string    `json:"phone"`                // 联系方式
	TaxNo       string    `json:"tax_no"`               // 机构代码（税号）
	BankAccount string    `json:"bank_account"`         // 对公账户
	Bank        string    `json:"bank"`                 // 开户行
	Remark      string    `json:"remark"`               // 备注
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// customerPayload 客户字段的提交体（新增与编辑共用）。
type customerPayload struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	LegalPerson string `json:"legal_person"`
	Contact     string `json:"contact"`
	Phone       string `json:"phone"`
	TaxNo       string `json:"tax_no"`
	BankAccount string `json:"bank_account"`
	Bank        string `json:"bank"`
	Remark      string `json:"remark"`
}

func (p customerPayload) toCustomer(userID uint) Customer {
	return Customer{
		UserID:      userID,
		Name:        strings.TrimSpace(p.Name),
		Address:     strings.TrimSpace(p.Address),
		LegalPerson: strings.TrimSpace(p.LegalPerson),
		Contact:     strings.TrimSpace(p.Contact),
		Phone:       strings.TrimSpace(p.Phone),
		TaxNo:       strings.TrimSpace(p.TaxNo),
		BankAccount: strings.TrimSpace(p.BankAccount),
		Bank:        strings.TrimSpace(p.Bank),
		Remark:      strings.TrimSpace(p.Remark),
	}
}

// handleListCustomers 分页返回客户档案，支持关键字模糊查询
// （公司名称/联系人/联系方式/地址/法人，覆盖「模糊查询一键带入」的诉求）。
func handleListCustomers(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page := utils.Atoi(c.Query("page"), 1)
		pageSize := utils.Atoi(c.Query("pageSize"), 20)
		keyword := strings.TrimSpace(c.Query("keyword"))
		uid := currentUserID(c)

		query := db.Model(&Customer{}).Where("user_id = ?", uid)
		if keyword != "" {
			like := "%" + keyword + "%"
			query = query.Where(
				"name LIKE ? OR contact LIKE ? OR phone LIKE ? OR address LIKE ? OR legal_person LIKE ?",
				like, like, like, like, like,
			)
		}

		var total int64
		if err := query.Count(&total).Error; err != nil {
			response.ErrorInternal(c, "查询客户失败")
			return
		}

		var items []Customer
		if err := query.
			Order("id DESC").
			Offset(utils.Offset(page, pageSize)).
			Limit(pageSize).
			Find(&items).Error; err != nil {
			response.ErrorInternal(c, "查询客户失败")
			return
		}

		response.SuccessPage(c, items, total, page, pageSize)
	}
}

func handleCreateCustomer(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req customerPayload
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "公司名称不能为空")
			return
		}
		if strings.TrimSpace(req.Name) == "" {
			response.ErrorBadRequest(c, "公司名称不能为空")
			return
		}

		customer := req.toCustomer(currentUserID(c))
		if err := db.Create(&customer).Error; err != nil {
			response.ErrorInternal(c, "保存客户失败")
			return
		}
		audit.Log(db, c, "contract_customer_create", "contract_customer", customer.ID, "新增客户 "+customer.Name)
		response.Success(c, customer)
	}
}

func handleUpdateCustomer(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}

		var customer Customer
		if err := db.Where("id = ? AND user_id = ?", id, currentUserID(c)).First(&customer).Error; err != nil {
			response.ErrorNotFound(c, "客户不存在")
			return
		}

		var req customerPayload
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "公司名称不能为空")
			return
		}
		if strings.TrimSpace(req.Name) == "" {
			response.ErrorBadRequest(c, "公司名称不能为空")
			return
		}

		next := req.toCustomer(customer.UserID)
		next.ID = customer.ID
		next.CreatedAt = customer.CreatedAt
		if err := db.Save(&next).Error; err != nil {
			response.ErrorInternal(c, "保存客户失败")
			return
		}
		audit.Log(db, c, "contract_customer_update", "contract_customer", next.ID, "更新客户 "+next.Name)
		response.Success(c, &next)
	}
}

func handleDeleteCustomer(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			response.ErrorBadRequest(c, "无效的 ID")
			return
		}

		var customer Customer
		if err := db.Where("id = ? AND user_id = ?", id, currentUserID(c)).First(&customer).Error; err != nil {
			response.ErrorNotFound(c, "客户不存在")
			return
		}
		if err := db.Delete(&customer).Error; err != nil {
			response.ErrorInternal(c, "删除客户失败")
			return
		}
		audit.Log(db, c, "contract_customer_delete", "contract_customer", customer.ID, "删除客户 "+customer.Name)
		response.Success(c, nil)
	}
}
