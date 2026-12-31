// Package users implements admin user management.
package users

import (
	"errors"
	"strings"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/auth"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct{ DB *gorm.DB }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("", h.list)
	rg.POST("", h.create)
	rg.GET("/:id", h.get)
	rg.PUT("/:id", h.update)
	rg.PATCH("/:id/status", h.setStatus)
	rg.POST("/:id/reset-password", h.resetPassword)
}

func (h *Handler) list(c *gin.Context) {
	page, per := httpx.Page(c, 25, 100)
	q := h.DB.Model(&models.User{}).Preload("Role")
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("lower(email) LIKE ? OR lower(first_name || ' ' || last_name) LIKE ?", like, like)
	}
	if r := c.Query("role"); r != "" {
		q = q.Where("role_id = (SELECT id FROM roles WHERE name = ?)", strings.ToUpper(r))
	}
	if a := c.Query("active"); a != "" {
		q = q.Where("is_active = ?", a == "true")
	}
	out := []models.User{}
	total, err := httpx.Paginate(q.Order(httpx.Sort(c, map[string]string{"email": "email", "created_at": "created_at", "name": "first_name"}, "created_at DESC")), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) get(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var u models.User
	if err := h.DB.Preload("Role").First(&u, id).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, u)
}

type createReq struct {
	Email     string `json:"email" binding:"required,email,max=255"`
	Password  string `json:"password" binding:"required,min=8,max=72"`
	FirstName string `json:"first_name" binding:"required,max=100"`
	LastName  string `json:"last_name" binding:"max=100"`
	Phone     string `json:"phone" binding:"max=40"`
	Role      string `json:"role" binding:"required,oneof=ADMIN MANAGER CUSTOMER"`
}

func roleID(tx *gorm.DB, name string) (int64, error) {
	var id int64
	err := tx.Raw(`SELECT id FROM roles WHERE name = ?`, name).Scan(&id).Error
	if id == 0 {
		return 0, httpx.BadRequest("unknown role")
	}
	return id, err
}

func (h *Handler) create(c *gin.Context) {
	var r createReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	rid, err := roleID(h.DB, r.Role)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	hash, _ := auth.HashPassword(r.Password)
	u := models.User{Email: strings.ToLower(strings.TrimSpace(r.Email)), PasswordHash: hash, FirstName: r.FirstName, LastName: r.LastName, Phone: r.Phone, RoleID: rid, IsActive: true}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&u).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return httpx.Conflict("A user with this email already exists")
			}
			return err
		}
		if r.Role == "CUSTOMER" {
			uid := u.ID
			return tx.Create(&models.Customer{UserID: &uid, FirstName: u.FirstName, LastName: u.LastName, Email: u.Email, Phone: u.Phone}).Error
		}
		return nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "user.created", "user", u.ID, gin.H{"email": u.Email, "role": r.Role})
	h.DB.Preload("Role").First(&u, u.ID)
	httpx.Created(c, u)
}

type updateReq struct {
	FirstName *string `json:"first_name" binding:"omitempty,max=100"`
	LastName  *string `json:"last_name" binding:"omitempty,max=100"`
	Phone     *string `json:"phone" binding:"omitempty,max=40"`
	Email     *string `json:"email" binding:"omitempty,email"`
	Role      *string `json:"role" binding:"omitempty,oneof=ADMIN MANAGER CUSTOMER"`
}

func (h *Handler) update(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r updateReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	var u models.User
	if err := h.DB.Preload("Role").First(&u, id).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	upd := map[string]any{}
	if r.FirstName != nil {
		upd["first_name"] = *r.FirstName
	}
	if r.LastName != nil {
		upd["last_name"] = *r.LastName
	}
	if r.Phone != nil {
		upd["phone"] = *r.Phone
	}
	if r.Email != nil {
		upd["email"] = strings.ToLower(*r.Email)
	}
	if r.Role != nil && *r.Role != u.Role.Name {
		if id == c.GetInt64("user_id") {
			httpx.Fail(c, httpx.BadRequest("You cannot change your own role"))
			return
		}
		rid, err := roleID(h.DB, *r.Role)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		upd["role_id"] = rid
		h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now())
	}
	if len(upd) > 0 {
		if err := h.DB.Model(&u).Updates(upd).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				err = httpx.Conflict("A user with this email already exists")
			}
			httpx.Fail(c, err)
			return
		}
	}
	audit.Log(h.DB, c, "user.updated", "user", id, upd)
	h.DB.Preload("Role").First(&u, id)
	httpx.OK(c, u)
}

type statusReq struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

func (h *Handler) setStatus(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r statusReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if id == c.GetInt64("user_id") && !*r.IsActive {
		httpx.Fail(c, httpx.BadRequest("You cannot deactivate your own account"))
		return
	}
	res := h.DB.Model(&models.User{}).Where("id = ?", id).Update("is_active", *r.IsActive)
	if res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	if !*r.IsActive {
		h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now())
	}
	audit.Log(h.DB, c, "user.status_changed", "user", id, gin.H{"is_active": *r.IsActive})
	httpx.OK(c, gin.H{"id": id, "is_active": *r.IsActive})
}

type resetReq struct {
	NewPassword string `json:"new_password" binding:"required,min=8,max=72"`
}

func (h *Handler) resetPassword(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r resetReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	hash, _ := auth.HashPassword(r.NewPassword)
	if h.DB.Model(&models.User{}).Where("id = ?", id).Update("password_hash", hash).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now())
	audit.Log(h.DB, c, "user.password_reset", "user", id, nil)
	httpx.OK(c, gin.H{"reset": true})
}
