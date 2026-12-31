// Package roles lets admins view roles and configure which permissions managers hold.
package roles

import (
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	DB         *gorm.DB
	Invalidate func()
}

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("", h.list)
	rg.GET("/permissions", h.permissions)
	rg.PUT("/:id/permissions", h.setPermissions)
}

func (h *Handler) list(c *gin.Context) {
	out := []models.Role{}
	if err := h.DB.Preload("Permissions").Order("id").Find(&out).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) permissions(c *gin.Context) {
	out := []models.Permission{}
	h.DB.Order("code").Find(&out)
	httpx.OK(c, out)
}

type setReq struct {
	Permissions []string `json:"permissions" binding:"required"`
}

// Admin keeps every permission and customers never receive staff permissions; only MANAGER is configurable.
func (h *Handler) setPermissions(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r setReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	var role models.Role
	if err := h.DB.First(&role, id).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	if role.Name != "MANAGER" {
		httpx.Fail(c, httpx.BadRequest("Only manager permissions can be configured"))
		return
	}
	// Managers may never manage users, roles or system settings.
	blocked := map[string]bool{"users.manage": true, "roles.manage": true, "settings.manage": true, "audit.view": true}
	for _, p := range r.Permissions {
		if blocked[p] {
			httpx.Fail(c, httpx.BadRequest("Managers cannot be granted "+p))
			return
		}
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM role_permissions WHERE role_id = ?`, id).Error; err != nil {
			return err
		}
		if len(r.Permissions) == 0 {
			return nil
		}
		return tx.Exec(`INSERT INTO role_permissions (role_id, permission_id) SELECT ?, id FROM permissions WHERE code IN ?`, id, r.Permissions).Error
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.Invalidate()
	audit.Log(h.DB, c, "role.permissions_updated", "role", id, gin.H{"permissions": r.Permissions})
	h.DB.Preload("Permissions").First(&role, id)
	httpx.OK(c, role)
}
