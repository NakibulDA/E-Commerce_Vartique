// Package httpx holds the shared JSON envelope, error handling and pagination helpers.
package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

// AppError is a typed error that maps to an HTTP status.
type AppError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func (e *AppError) Error() string { return e.Message }

func E(status int, code, msg string) *AppError { return &AppError{Status: status, Code: code, Message: msg} }

var (
	ErrUnauthorized = E(http.StatusUnauthorized, "unauthorized", "Authentication required")
	ErrForbidden    = E(http.StatusForbidden, "forbidden", "You do not have permission to do this")
	ErrNotFound     = E(http.StatusNotFound, "not_found", "Resource not found")
)

func BadRequest(msg string) *AppError { return E(http.StatusBadRequest, "bad_request", msg) }
func Conflict(msg string) *AppError   { return E(http.StatusConflict, "conflict", msg) }
func Unprocessable(msg string) *AppError {
	return E(http.StatusUnprocessableEntity, "unprocessable", msg)
}

type Meta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

func OK(c *gin.Context, data any)           { c.JSON(http.StatusOK, gin.H{"data": data}) }
func Created(c *gin.Context, data any)      { c.JSON(http.StatusCreated, gin.H{"data": data}) }
func List(c *gin.Context, data any, m Meta) { c.JSON(http.StatusOK, gin.H{"data": data, "meta": m}) }

// Fail writes a consistent error response for any error.
func Fail(c *gin.Context, err error) {
	var ae *AppError
	var ve validator.ValidationErrors
	switch {
	case errors.As(err, &ae):
	case errors.As(err, &ve):
		fields := map[string]string{}
		for _, f := range ve {
			fields[snake(f.Field())] = f.Tag()
		}
		ae = &AppError{Status: http.StatusBadRequest, Code: "validation_failed", Message: "Some fields are invalid", Details: fields}
	case errors.Is(err, gorm.ErrRecordNotFound):
		ae = ErrNotFound
	default:
		slog.Error("internal error", "err", err, "path", c.FullPath())
		ae = E(http.StatusInternalServerError, "internal", "Internal server error")
	}
	c.AbortWithStatusJSON(ae.Status, gin.H{"error": ae})
}

// Bind decodes and validates the JSON body.
func Bind(c *gin.Context, v any) error {
	if err := c.ShouldBindJSON(v); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return err
		}
		return BadRequest("Invalid request body: " + err.Error())
	}
	return nil
}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Page reads ?page and ?per_page with sane bounds.
func Page(c *gin.Context, def, max int) (page, per int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	per, _ = strconv.Atoi(c.DefaultQuery("per_page", strconv.Itoa(def)))
	if page < 1 {
		page = 1
	}
	if per < 1 {
		per = def
	}
	if per > max {
		per = max
	}
	return
}

// Paginate applies offset/limit and returns the total count.
func Paginate(q *gorm.DB, page, per int, out any) (int64, error) {
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, q.Offset((page - 1) * per).Limit(per).Find(out).Error
}

// Sort returns a safe ORDER BY clause from ?sort=field or ?sort=-field limited to an allow-list.
func Sort(c *gin.Context, allowed map[string]string, def string) string {
	s := c.Query("sort")
	desc := strings.HasPrefix(s, "-")
	col, ok := allowed[strings.TrimPrefix(s, "-")]
	if !ok {
		return def
	}
	if desc {
		return col + " DESC"
	}
	return col + " ASC"
}

func ID(c *gin.Context, name string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, BadRequest(fmt.Sprintf("invalid %s", name))
	}
	return id, nil
}

// R2 rounds a money amount to cents.
func R2(f float64) float64 {
	if f < 0 {
		return -float64(int64(-f*100+0.5)) / 100
	}
	return float64(int64(f*100+0.5)) / 100
}
