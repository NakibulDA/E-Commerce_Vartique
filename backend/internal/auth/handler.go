package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Handler struct {
	DB         *gorm.DB
	Tokens     *Tokens
	RefreshTTL time.Duration
	PermsFor   func(roleID int64) map[string]bool
}

type UserView struct {
	ID          int64    `json:"id"`
	Email       string   `json:"email"`
	FirstName   string   `json:"first_name"`
	LastName    string   `json:"last_name"`
	Phone       string   `json:"phone"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	CustomerID  *int64   `json:"customer_id,omitempty"`
}

type session struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserView  `json:"user"`
}

func (h *Handler) view(u *models.User) UserView {
	v := UserView{ID: u.ID, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName, Phone: u.Phone, Permissions: []string{}}
	if u.Role != nil {
		v.Role = u.Role.Name
	}
	for code := range h.PermsFor(u.RoleID) {
		v.Permissions = append(v.Permissions, code)
	}
	if v.Role == "CUSTOMER" {
		var cid int64
		h.DB.Raw(`SELECT id FROM customers WHERE user_id = ?`, u.ID).Scan(&cid)
		if cid != 0 {
			v.CustomerID = &cid
		}
	}
	return v
}

func (h *Handler) issue(c *gin.Context, u *models.User) (*session, error) {
	at, exp, err := h.Tokens.Access(u.ID, u.Role.Name)
	if err != nil {
		return nil, err
	}
	raw, hash, err := NewRefresh()
	if err != nil {
		return nil, err
	}
	ua := c.Request.UserAgent()
	if len(ua) > 250 {
		ua = ua[:250]
	}
	if err := h.DB.Create(&models.RefreshToken{UserID: u.ID, TokenHash: hash, ExpiresAt: time.Now().Add(h.RefreshTTL), UserAgent: ua}).Error; err != nil {
		return nil, err
	}
	return &session{AccessToken: at, RefreshToken: raw, ExpiresAt: exp, User: h.view(u)}, nil
}

type registerReq struct {
	Email     string `json:"email" binding:"required,email,max=255"`
	Password  string `json:"password" binding:"required,min=8,max=72"`
	FirstName string `json:"first_name" binding:"required,max=100"`
	LastName  string `json:"last_name" binding:"max=100"`
	Phone     string `json:"phone" binding:"max=40"`
}

// Register creates a CUSTOMER account and its customer profile.
func (h *Handler) Register(c *gin.Context) {
	var r registerReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	hash, err := HashPassword(r.Password)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var u models.User
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.Where("name = ?", "CUSTOMER").First(&role).Error; err != nil {
			return err
		}
		u = models.User{Email: r.Email, PasswordHash: hash, FirstName: r.FirstName, LastName: r.LastName, Phone: r.Phone, RoleID: role.ID, IsActive: true, Role: &role}
		if err := tx.Omit("Role").Create(&u).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return httpx.Conflict("An account with this email already exists")
			}
			return err
		}
		// Link an existing guest customer record with the same email, or create one.
		var cust models.Customer
		if tx.Where("user_id IS NULL AND lower(email) = ?", r.Email).First(&cust).Error == nil {
			return tx.Model(&cust).Updates(map[string]any{"user_id": u.ID, "first_name": r.FirstName, "last_name": r.LastName}).Error
		}
		uid := u.ID
		return tx.Create(&models.Customer{UserID: &uid, FirstName: r.FirstName, LastName: r.LastName, Email: r.Email, Phone: r.Phone}).Error
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	s, err := h.issue(c, &u)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, s)
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var r loginReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	var u models.User
	err := h.DB.Preload("Role").Where("lower(email) = ?", strings.ToLower(strings.TrimSpace(r.Email))).First(&u).Error
	if err != nil || !CheckPassword(u.PasswordHash, r.Password) {
		httpx.Fail(c, httpx.E(http.StatusUnauthorized, "invalid_credentials", "Incorrect email or password"))
		return
	}
	if !u.IsActive {
		httpx.Fail(c, httpx.E(http.StatusForbidden, "account_disabled", "This account has been deactivated. Please contact the store."))
		return
	}
	now := time.Now()
	h.DB.Model(&u).UpdateColumn("last_login_at", now)
	if u.Role.Name != "CUSTOMER" {
		audit.Log(h.DB, c, "auth.login", "user", u.ID, gin.H{"role": u.Role.Name})
	}
	s, err := h.issue(c, &u)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, s)
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh rotates the refresh token: the old one is revoked and a new pair is issued.
// Reuse of a revoked token revokes all of the user's sessions.
func (h *Handler) Refresh(c *gin.Context) {
	var r refreshReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	var s *session
	var reusedBy int64
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var rt models.RefreshToken
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", HashRefresh(r.RefreshToken)).First(&rt).Error; err != nil {
			return httpx.ErrUnauthorized
		}
		if rt.RevokedAt != nil {
			reusedBy = rt.UserID
			return httpx.E(http.StatusUnauthorized, "token_reused", "Session expired. Please sign in again.")
		}
		if time.Now().After(rt.ExpiresAt) {
			return httpx.E(http.StatusUnauthorized, "token_expired", "Session expired. Please sign in again.")
		}
		var u models.User
		if err := tx.Preload("Role").First(&u, rt.UserID).Error; err != nil || !u.IsActive {
			return httpx.ErrUnauthorized
		}
		if err := tx.Model(&rt).Update("revoked_at", time.Now()).Error; err != nil {
			return err
		}
		var err error
		h2 := *h
		h2.DB = tx
		s, err = h2.issue(c, &u)
		return err
	})
	if reusedBy != 0 {
		// A rotated token was replayed: assume it was stolen and end every session of this user.
		h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", reusedBy).Update("revoked_at", time.Now())
		audit.Log(h.DB, c, "auth.refresh_token_reused", "user", reusedBy, nil)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, s)
}

func (h *Handler) Logout(c *gin.Context) {
	var r refreshReq
	if err := c.ShouldBindJSON(&r); err == nil {
		h.DB.Model(&models.RefreshToken{}).Where("token_hash = ? AND revoked_at IS NULL", HashRefresh(r.RefreshToken)).Update("revoked_at", time.Now())
	}
	httpx.OK(c, gin.H{"logged_out": true})
}

func (h *Handler) Me(c *gin.Context) {
	var u models.User
	if err := h.DB.Preload("Role").First(&u, c.GetInt64("user_id")).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, h.view(&u))
}

type changePwReq struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var r changePwReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	var u models.User
	if err := h.DB.First(&u, c.GetInt64("user_id")).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	if !CheckPassword(u.PasswordHash, r.CurrentPassword) {
		httpx.Fail(c, httpx.BadRequest("Current password is incorrect"))
		return
	}
	hash, _ := HashPassword(r.NewPassword)
	h.DB.Model(&u).Update("password_hash", hash)
	h.DB.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", u.ID).Update("revoked_at", time.Now())
	audit.Log(h.DB, c, "auth.password_changed", "user", u.ID, nil)
	httpx.OK(c, gin.H{"changed": true})
}
