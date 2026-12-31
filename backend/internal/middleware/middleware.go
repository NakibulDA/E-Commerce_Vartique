// Package middleware provides authentication, RBAC, CORS, rate limiting, logging and security headers.
package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/auth"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Principal is the authenticated user attached to the request context.
type Principal struct {
	ID          int64
	Email       string
	Role        string
	RoleID      int64
	Permissions map[string]bool
}

func (p *Principal) Can(perm string) bool { return p.Role == "ADMIN" || p.Permissions[perm] }

// Perms caches role → permission codes; invalidated when an admin edits a role.
type Perms struct {
	db *gorm.DB
	mu sync.RWMutex
	m  map[int64]map[string]bool
}

func NewPerms(db *gorm.DB) *Perms { return &Perms{db: db, m: map[int64]map[string]bool{}} }

func (p *Perms) For(roleID int64) map[string]bool {
	p.mu.RLock()
	v, ok := p.m[roleID]
	p.mu.RUnlock()
	if ok {
		return v
	}
	var codes []string
	p.db.Raw(`SELECT p.code FROM permissions p JOIN role_permissions rp ON rp.permission_id = p.id WHERE rp.role_id = ?`, roleID).Scan(&codes)
	v = map[string]bool{}
	for _, c := range codes {
		v[c] = true
	}
	p.mu.Lock()
	p.m[roleID] = v
	p.mu.Unlock()
	return v
}

func (p *Perms) Invalidate() { p.mu.Lock(); p.m = map[int64]map[string]bool{}; p.mu.Unlock() }

type userRow struct {
	ID       int64
	Email    string
	RoleID   int64
	RoleName string
	IsActive bool
}

// Authenticate parses a Bearer token when present and loads the user. It never rejects;
// use Required/RequirePerm/RequireRole for that.
func Authenticate(db *gorm.DB, tokens *auth.Tokens, perms *Perms) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.Next()
			return
		}
		claims, err := tokens.Parse(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			httpx.Fail(c, httpx.E(http.StatusUnauthorized, "invalid_token", "Your session has expired. Please sign in again."))
			return
		}
		id, _ := strconv.ParseInt(claims.Subject, 10, 64)
		var u userRow
		db.Raw(`SELECT u.id, u.email, u.role_id, r.name AS role_name, u.is_active FROM users u JOIN roles r ON r.id = u.role_id WHERE u.id = ? AND u.deleted_at IS NULL`, id).Scan(&u)
		if u.ID == 0 || !u.IsActive {
			httpx.Fail(c, httpx.E(http.StatusUnauthorized, "account_disabled", "This account is not active"))
			return
		}
		p := &Principal{ID: u.ID, Email: u.Email, Role: u.RoleName, RoleID: u.RoleID, Permissions: perms.For(u.RoleID)}
		c.Set("principal", p)
		c.Set("user_id", u.ID)
		c.Next()
	}
}

func Current(c *gin.Context) *Principal {
	if v, ok := c.Get("principal"); ok {
		return v.(*Principal)
	}
	return nil
}

func Required() gin.HandlerFunc {
	return func(c *gin.Context) {
		if Current(c) == nil {
			httpx.Fail(c, httpx.ErrUnauthorized)
			return
		}
		c.Next()
	}
}

// RequireRole allows only the listed roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Current(c)
		if p == nil {
			httpx.Fail(c, httpx.ErrUnauthorized)
			return
		}
		for _, r := range roles {
			if p.Role == r {
				c.Next()
				return
			}
		}
		httpx.Fail(c, httpx.ErrForbidden)
	}
}

// RequirePerm allows staff holding any of the listed permissions. Customers never pass.
func RequirePerm(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Current(c)
		if p == nil {
			httpx.Fail(c, httpx.ErrUnauthorized)
			return
		}
		if p.Role != "CUSTOMER" {
			for _, code := range codes {
				if p.Can(code) {
					c.Next()
					return
				}
			}
		}
		httpx.Fail(c, httpx.ErrForbidden)
	}
}

// RateLimit is a simple fixed-window limiter per client IP (in memory, per instance).
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	type bucket struct {
		n     int
		reset time.Time
	}
	var mu sync.Mutex
	m := map[string]*bucket{}
	return func(c *gin.Context) {
		key := c.ClientIP() + c.FullPath()
		now := time.Now()
		mu.Lock()
		b, ok := m[key]
		if !ok || now.After(b.reset) {
			b = &bucket{reset: now.Add(window)}
			m[key] = b
		}
		b.n++
		over := b.n > limit
		if len(m) > 10000 {
			m = map[string]*bucket{}
		}
		mu.Unlock()
		if over {
			httpx.Fail(c, httpx.E(http.StatusTooManyRequests, "rate_limited", "Too many attempts. Please wait a minute and try again."))
			return
		}
		c.Next()
	}
}

func CORS(origins []string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, o := range origins {
		allowed[o] = true
	}
	return func(c *gin.Context) {
		o := c.GetHeader("Origin")
		if o != "" && (allowed[o] || allowed["*"]) {
			c.Header("Access-Control-Allow-Origin", o)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Max-Age", "600")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("request", "method", c.Request.Method, "path", c.Request.URL.Path, "status", c.Writer.Status(),
			"ms", time.Since(start).Milliseconds(), "ip", c.ClientIP())
	}
}
