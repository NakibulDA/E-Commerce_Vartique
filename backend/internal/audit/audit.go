// Package audit records sensitive administrative actions.
package audit

import (
	"encoding/json"
	"log/slog"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Log writes an audit entry. Failures are logged but never block the request.
func Log(db *gorm.DB, c *gin.Context, action, entity string, entityID int64, details any) {
	b, _ := json.Marshal(details)
	if details == nil {
		b = []byte("{}")
	}
	e := models.AuditLog{Action: action, Entity: entity, Details: b}
	if entityID != 0 {
		e.EntityID = &entityID
	}
	if c != nil {
		e.IP = c.ClientIP()
		if v, ok := c.Get("user_id"); ok {
			id := v.(int64)
			e.UserID = &id
		}
	}
	if err := db.Create(&e).Error; err != nil {
		slog.Error("audit log failed", "err", err, "action", action)
	}
}
