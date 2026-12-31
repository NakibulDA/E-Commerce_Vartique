package orders

import (
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"encoding/json"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/payments"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	Svc           *Service
	WebhookSecret string
	AllowMockPay  bool
}

// RegisterPublic mounts checkout and order tracking (auth optional).
func (h *Handler) RegisterPublic(rg *gin.RouterGroup) {
	rg.POST("/checkout/quote", h.quote)
	rg.POST("/checkout", middleware.RateLimit(20, time.Minute), h.checkout)
	rg.GET("/orders/track", middleware.RateLimit(30, time.Minute), h.track)
	rg.POST("/payments/webhook/stripe", h.stripeWebhook)
	rg.POST("/payments/mock/confirm", h.mockConfirm)
}

// RegisterStaff mounts order management routes.
func (h *Handler) RegisterStaff(rg *gin.RouterGroup) {
	rg.GET("/orders", middleware.RequirePerm("orders.view"), h.list)
	rg.GET("/orders/:id", middleware.RequirePerm("orders.view"), h.get)
	rg.PATCH("/orders/:id/status", middleware.RequirePerm("orders.update"), h.status)
	rg.POST("/orders/:id/mark-paid", middleware.RequirePerm("orders.update"), h.markPaid)
	rg.POST("/orders/:id/cancel", middleware.RequirePerm("orders.cancel"), h.cancel)
	rg.POST("/orders/:id/refund", middleware.RequirePerm("orders.refund"), h.refund)
	rg.GET("/payments", middleware.RequirePerm("payments.view"), h.payments)
}

type quoteReq struct {
	Items []ItemInput `json:"items" binding:"required,min=1,dive"`
}

func (h *Handler) quote(c *gin.Context) {
	var r quoteReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	q, err := h.Svc.Quote(r.Items)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, q)
}

func (h *Handler) checkout(c *gin.Context) {
	var in PlaceInput
	if err := httpx.Bind(c, &in); err != nil {
		httpx.Fail(c, err)
		return
	}
	in.Channel = "online"
	in.CustomerID = nil // customers cannot place orders for others
	in.PaymentMethod = ""
	in.IdempotencyKey = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if len(in.IdempotencyKey) > 64 {
		httpx.Fail(c, httpx.BadRequest("Idempotency-Key is too long"))
		return
	}
	if p := middleware.Current(c); p != nil {
		uid := p.ID
		in.UserID = &uid
	}
	res, err := h.Svc.Place(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if res.Reused {
		httpx.OK(c, res)
		return
	}
	httpx.Created(c, res)
}

// track lets guests look up an order with its number and the email or phone used at checkout.
func (h *Handler) track(c *gin.Context) {
	num, contact := strings.ToUpper(strings.TrimSpace(c.Query("number"))), strings.ToLower(strings.TrimSpace(c.Query("contact")))
	if num == "" || contact == "" {
		httpx.Fail(c, httpx.BadRequest("Order number and email or phone are required"))
		return
	}
	var o models.Order
	err := h.Svc.DB.Preload("Items").Preload("Shipments").Where("order_number = ? AND (lower(contact_email) = ? OR contact_phone = ?)", num, contact, c.Query("contact")).First(&o).Error
	if err != nil {
		httpx.Fail(c, httpx.E(http.StatusNotFound, "not_found", "We couldn't find an order with those details"))
		return
	}
	httpx.OK(c, publicOrder(&o))
}

// publicOrder hides internal cost data from customer-facing responses.
func publicOrder(o *models.Order) *models.Order {
	o.CostTotal = 0
	for i := range o.Items {
		o.Items[i].UnitCost = 0
	}
	return o
}

func (h *Handler) list(c *gin.Context) {
	page, per := httpx.Page(c, 25, 200)
	q := h.Svc.DB.Model(&models.Order{}).Preload("Customer")
	for _, f := range []string{"status", "payment_status", "fulfillment_method", "channel", "fulfillment_status"} {
		if v := c.Query(f); v != "" {
			q = q.Where(f+" = ?", v)
		}
	}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("lower(order_number) LIKE ? OR lower(contact_name) LIKE ? OR lower(contact_email) LIKE ? OR contact_phone LIKE ?", like, like, like, like)
	}
	if v := c.Query("customer_id"); v != "" {
		q = q.Where("customer_id = ?", v)
	}
	if v := c.Query("from"); v != "" {
		q = q.Where("placed_at >= ?", v)
	}
	if v := c.Query("to"); v != "" {
		q = q.Where("placed_at < (?::date + 1)", v)
	}
	out := []models.Order{}
	total, err := httpx.Paginate(q.Order(httpx.Sort(c, map[string]string{"placed_at": "placed_at", "total": "grand_total", "number": "order_number"}, "placed_at DESC")), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	fin := middleware.Current(c).Can("reports.financial")
	for i := range out {
		if !fin {
			out[i].CostTotal = 0
		}
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) get(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	o, err := h.Svc.Get(id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !middleware.Current(c).Can("reports.financial") {
		publicOrder(o)
	}
	if !middleware.Current(c).Can("payments.view") {
		o.Payments = nil
	}
	httpx.OK(c, o)
}

type statusReq struct {
	Status         string `json:"status" binding:"required,oneof=processing ready shipped delivered completed"`
	Carrier        string `json:"carrier" binding:"max=50"`
	TrackingNumber string `json:"tracking_number" binding:"max=100"`
}

func (h *Handler) status(c *gin.Context) {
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
	o, err := h.Svc.UpdateStatus(c.Request.Context(), id, r.Status, r.Carrier, r.TrackingNumber)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.Svc.DB, c, "order.status_changed", "order", id, r)
	httpx.OK(c, o)
}

type markPaidReq struct {
	Method string `json:"method" binding:"required,oneof=cash card"`
}

// markPaid records an in-store payment for a "pay at pickup" order.
func (h *Handler) markPaid(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r markPaidReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	uid := c.GetInt64("user_id")
	if err := h.Svc.MarkPaid(c.Request.Context(), id, "in_store", "", r.Method, 0, &uid); err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.Svc.DB, c, "order.marked_paid", "order", id, r)
	o, _ := h.Svc.Get(id)
	httpx.OK(c, o)
}

type cancelReq struct {
	Reason string `json:"reason" binding:"required,max=500"`
}

func (h *Handler) cancel(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r cancelReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	// Cancelling a paid order refunds it, which requires the refund permission.
	if o, err := h.Svc.Get(id); err == nil && o.PaymentStatus == "paid" && !middleware.Current(c).Can("orders.refund") {
		httpx.Fail(c, httpx.E(http.StatusForbidden, "forbidden", "This order is paid. Cancelling it issues a refund, which needs refund permission."))
		return
	}
	uid := c.GetInt64("user_id")
	if err := h.Svc.Cancel(c.Request.Context(), id, r.Reason, &uid, true); err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.Svc.DB, c, "order.cancelled", "order", id, r)
	o, _ := h.Svc.Get(id)
	httpx.OK(c, o)
}

func (h *Handler) refund(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r RefundInput
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	uid := c.GetInt64("user_id")
	ref, err := h.Svc.Refund(c.Request.Context(), id, r, &uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.Svc.DB, c, "order.refunded", "order", id, r)
	httpx.Created(c, ref)
}

func (h *Handler) payments(c *gin.Context) {
	page, per := httpx.Page(c, 50, 200)
	q := h.Svc.DB.Model(&models.Payment{})
	if v := c.Query("status"); v != "" {
		q = q.Where("status = ?", v)
	}
	if v := c.Query("order_id"); v != "" {
		q = q.Where("order_id = ?", v)
	}
	out := []models.Payment{}
	total, err := httpx.Paginate(q.Order("created_at DESC"), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

// stripeWebhook marks orders paid when Stripe confirms a PaymentIntent.
func (h *Handler) stripeWebhook(c *gin.Context) {
	if h.WebhookSecret == "" {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		httpx.Fail(c, httpx.BadRequest("unreadable body"))
		return
	}
	if err := payments.VerifyStripeSignature(body, c.GetHeader("Stripe-Signature"), h.WebhookSecret, time.Now()); err != nil {
		httpx.Fail(c, httpx.E(http.StatusBadRequest, "invalid_signature", err.Error()))
		return
	}
	var ev struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				ID       string            `json:"id"`
				Amount   int64             `json:"amount_received"`
				Metadata map[string]string `json:"metadata"`
			} `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &ev); err != nil {
		httpx.Fail(c, httpx.BadRequest("invalid event"))
		return
	}
	obj := ev.Data.Object
	var o models.Order
	if h.Svc.DB.Where("order_number = ?", obj.Metadata["order_number"]).First(&o).Error != nil {
		c.JSON(http.StatusOK, gin.H{"received": true, "ignored": "unknown order"})
		return
	}
	switch ev.Type {
	case "payment_intent.succeeded":
		if err := h.Svc.MarkPaid(c.Request.Context(), o.ID, "stripe", obj.ID, "card", float64(obj.Amount)/100, nil); err != nil {
			slog.Error("webhook mark paid", "order", o.OrderNumber, "err", err)
		}
	case "payment_intent.payment_failed":
		h.Svc.DB.Model(&models.Payment{}).Where("provider = 'stripe' AND provider_ref = ?", obj.ID).Update("status", "failed")
		h.Svc.DB.Model(&o).Where("payment_status = 'pending'").Update("payment_status", "failed")
	}
	c.JSON(http.StatusOK, gin.H{"received": true})
}

type mockConfirmReq struct {
	OrderNumber string `json:"order_number" binding:"required"`
}

// mockConfirm simulates a successful card payment when no payment gateway is configured (test mode only).
func (h *Handler) mockConfirm(c *gin.Context) {
	if !h.AllowMockPay {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	var r mockConfirmReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	var o models.Order
	if err := h.Svc.DB.Where("order_number = ?", r.OrderNumber).First(&o).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Svc.MarkPaid(c.Request.Context(), o.ID, "mock", "mock_pi_"+o.OrderNumber, "card", 0, nil); err != nil {
		httpx.Fail(c, err)
		return
	}
	out, _ := h.Svc.Get(o.ID)
	httpx.OK(c, publicOrder(out))
}
