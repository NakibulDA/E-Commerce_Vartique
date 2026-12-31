// Package settings manages store configuration (store info, shipping, payments, promotions, app) and tax rates.
package settings

import (
	"encoding/json"
	"errors"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var Keys = map[string]bool{"store": true, "shipping": true, "payments": true, "promotions": true, "app": true}

type Shipping struct {
	PickupEnabled        bool    `json:"pickup_enabled"`
	LocalDeliveryEnabled bool    `json:"local_delivery_enabled"`
	FreeDeliveryMin      float64 `json:"free_delivery_min"`
	DeliveryRadiusMiles  float64 `json:"delivery_radius_miles"`
	DeliveryFee          float64 `json:"delivery_fee"`
}

// Get decodes a settings key into out.
func Get(db *gorm.DB, key string, out any) error {
	var s models.StoreSetting
	if err := db.First(&s, "key = ?", key).Error; err != nil {
		return err
	}
	return json.Unmarshal(s.Value, out)
}

func GetShipping(db *gorm.DB) Shipping {
	s := Shipping{PickupEnabled: true, LocalDeliveryEnabled: true, FreeDeliveryMin: 50, DeliveryRadiusMiles: 10}
	_ = Get(db, "shipping", &s)
	return s
}

// DefaultTaxRate returns the active default sales tax rate (falls back to 6% Virginia).
func DefaultTaxRate(db *gorm.DB) float64 {
	var r float64
	if db.Raw(`SELECT rate FROM tax_rates WHERE is_default AND is_active LIMIT 1`).Scan(&r).Error != nil || r == 0 {
		var n int64
		db.Raw(`SELECT count(*) FROM tax_rates WHERE is_default AND is_active`).Scan(&n)
		if n == 0 {
			return 0.06
		}
	}
	return r
}

type Handler struct{ DB *gorm.DB }

func (h *Handler) RegisterPublic(rg *gin.RouterGroup) { rg.GET("/settings/public", h.public) }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/settings", h.all)
	rg.PUT("/settings/:key", h.put)
	rg.GET("/settings/tax-rates", h.listTax)
	rg.POST("/settings/tax-rates", h.createTax)
	rg.PUT("/settings/tax-rates/:id", h.updateTax)
}

func (h *Handler) public(c *gin.Context) {
	out := gin.H{"tax_rate": DefaultTaxRate(h.DB)}
	for _, k := range []string{"store", "shipping", "promotions"} {
		var v map[string]any
		if Get(h.DB, k, &v) == nil {
			out[k] = v
		}
	}
	var pay map[string]any
	if Get(h.DB, "payments", &pay) == nil {
		out["payments"] = gin.H{"currency": pay["currency"], "pay_in_store_enabled": pay["pay_in_store_enabled"]}
	}
	httpx.OK(c, out)
}

func (h *Handler) all(c *gin.Context) {
	rows := []models.StoreSetting{}
	h.DB.Order("key").Find(&rows)
	out := gin.H{}
	for _, r := range rows {
		out[r.Key] = r.Value
	}
	httpx.OK(c, out)
}

func (h *Handler) put(c *gin.Context) {
	key := c.Param("key")
	if !Keys[key] {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil || len(body) == 0 {
		httpx.Fail(c, httpx.BadRequest("Body must be a JSON object"))
		return
	}
	if key == "payments" {
		// Secrets are only read from environment variables, never stored in the database.
		for k := range body {
			if k == "secret_key" || k == "webhook_secret" || k == "api_key" {
				httpx.Fail(c, httpx.BadRequest("Payment secrets must be configured as environment variables"))
				return
			}
		}
	}
	b, _ := json.Marshal(body)
	uid := c.GetInt64("user_id")
	s := models.StoreSetting{Key: key, Value: b, UpdatedBy: &uid}
	if err := h.DB.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoUpdates: clause.Assignments(map[string]any{"value": b, "updated_by": uid, "updated_at": gorm.Expr("now()")})}).Create(&s).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "settings.updated", "setting", 0, gin.H{"key": key, "value": body})
	httpx.OK(c, gin.H{"key": key, "value": body})
}

func (h *Handler) listTax(c *gin.Context) {
	out := []models.TaxRate{}
	h.DB.Order("is_default DESC, name").Find(&out)
	httpx.OK(c, out)
}

func (h *Handler) saveTax(c *gin.Context, t *models.TaxRate) error {
	return h.DB.Transaction(func(tx *gorm.DB) error {
		if t.IsDefault {
			if err := tx.Model(&models.TaxRate{}).Where("id <> ? AND is_default", t.ID).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(t).Error
	})
}

func (h *Handler) createTax(c *gin.Context) {
	var t models.TaxRate
	if err := httpx.Bind(c, &t); err != nil {
		httpx.Fail(c, err)
		return
	}
	t.ID = 0
	t.IsActive = true
	if err := h.saveTax(c, &t); err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "tax_rate.created", "tax_rate", t.ID, t)
	httpx.Created(c, t)
}

func (h *Handler) updateTax(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var cur models.TaxRate
	if err := h.DB.First(&cur, id).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	var t models.TaxRate
	if err := httpx.Bind(c, &t); err != nil {
		httpx.Fail(c, err)
		return
	}
	t.ID, t.CreatedAt = id, cur.CreatedAt
	if err := h.saveTax(c, &t); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = httpx.Conflict("Only one default tax rate is allowed")
		}
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "tax_rate.updated", "tax_rate", id, gin.H{"before": cur, "after": t})
	httpx.OK(c, t)
}
