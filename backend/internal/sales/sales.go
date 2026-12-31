// Package sales records in-store sales and lists completed sales.
package sales

import (
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/orders"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/settings"
	"github.com/gin-gonic/gin"
)

type Handler struct{ Orders *orders.Service }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/sales", middleware.RequirePerm("sales.record"), h.record)
	rg.GET("/sales", middleware.RequirePerm("sales.view"), h.list)
	rg.GET("/sales/daily", middleware.RequirePerm("sales.view"), h.daily)
}

type recordReq struct {
	Items         []orders.ItemInput `json:"items" binding:"required,min=1,dive"`
	CustomerID    *int64             `json:"customer_id"`
	CustomerName  string             `json:"customer_name" binding:"max=200"`
	CustomerPhone string             `json:"customer_phone" binding:"max=40"`
	CustomerEmail string             `json:"customer_email" binding:"omitempty,email"`
	PaymentMethod string             `json:"payment_method" binding:"required,oneof=cash card"`
	Notes         string             `json:"notes" binding:"max=1000"`
}

// record creates a completed, paid in-store order and deducts stock immediately.
func (h *Handler) record(c *gin.Context) {
	var r recordReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	uid := c.GetInt64("user_id")
	key := c.GetHeader("Idempotency-Key")
	res, err := h.Orders.Place(c.Request.Context(), orders.PlaceInput{
		Items: r.Items, FulfillmentMethod: "pickup", Channel: "in_store", PaymentMethod: r.PaymentMethod, CustomerID: r.CustomerID,
		Contact: orders.Contact{Name: r.CustomerName, Phone: r.CustomerPhone, Email: r.CustomerEmail}, Notes: r.Notes,
		UserID: &uid, SoldBy: &uid, IdempotencyKey: key,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.Orders.DB, c, "sale.recorded", "order", res.Order.ID, gin.H{"total": res.Order.GrandTotal, "method": r.PaymentMethod})
	httpx.Created(c, res.Order)
}

func (h *Handler) list(c *gin.Context) {
	page, per := httpx.Page(c, 50, 200)
	q := h.Orders.DB.Model(&models.Sale{}).Preload("Order")
	if v := c.Query("channel"); v != "" {
		q = q.Where("channel = ?", v)
	}
	if v := c.Query("from"); v != "" {
		q = q.Where("sold_at >= ?", v)
	}
	if v := c.Query("to"); v != "" {
		q = q.Where("sold_at < (?::date + 1)", v)
	}
	out := []models.Sale{}
	total, err := httpx.Paginate(q.Order("sold_at DESC"), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !middleware.Current(c).Can("reports.financial") {
		for i := range out {
			out[i].CostTotal, out[i].GrossProfit = 0, 0
			if out[i].Order != nil {
				out[i].Order.CostTotal = 0
			}
		}
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

// daily returns today's sales (store time zone) against the configured target.
func (h *Handler) daily(c *gin.Context) {
	date := c.DefaultQuery("date", time.Now().In(storeTZ()).Format("2006-01-02"))
	var s struct {
		Orders   int64   `json:"orders"`
		Revenue  float64 `json:"revenue"`
		Tax      float64 `json:"tax"`
		Total    float64 `json:"total"`
		InStore  float64 `json:"in_store"`
		Online   float64 `json:"online"`
		Profit   float64 `json:"gross_profit,omitempty"`
		Target   float64 `json:"target"`
		Progress float64 `json:"progress_percent"`
		Date     string  `json:"date"`
	}
	h.Orders.DB.Raw(`SELECT COUNT(*) AS orders, COALESCE(SUM(subtotal),0) AS revenue, COALESCE(SUM(tax_total),0) AS tax, COALESCE(SUM(grand_total),0) AS total,
	  COALESCE(SUM(subtotal) FILTER (WHERE channel='in_store'),0) AS in_store, COALESCE(SUM(subtotal) FILTER (WHERE channel='online'),0) AS online,
	  COALESCE(SUM(gross_profit),0) AS profit FROM sales WHERE (sold_at AT TIME ZONE 'America/New_York')::date = ?`, date).Scan(&s)
	var app struct {
		DailySalesTarget float64 `json:"daily_sales_target"`
	}
	_ = settings.Get(h.Orders.DB, "app", &app)
	s.Target, s.Date = app.DailySalesTarget, date
	if s.Target > 0 {
		s.Progress = httpx.R2(s.Revenue / s.Target * 100)
	}
	if !middleware.Current(c).Can("reports.financial") {
		s.Profit = 0
	}
	httpx.OK(c, s)
}

func storeTZ() *time.Location {
	if l, err := time.LoadLocation("America/New_York"); err == nil {
		return l
	}
	return time.UTC
}
