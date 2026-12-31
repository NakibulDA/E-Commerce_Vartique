// Package customers implements staff customer views, customer self-service (/me) and support tickets.
package customers

import (
	"errors"
	"strings"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct{ DB *gorm.DB }

// RegisterStaff mounts customer management and support inbox routes.
func (h *Handler) RegisterStaff(rg *gin.RouterGroup) {
	rg.GET("/customers", middleware.RequirePerm("customers.view"), h.list)
	rg.GET("/customers/:id", middleware.RequirePerm("customers.view"), h.get)
	rg.PUT("/customers/:id/notes", middleware.RequirePerm("customers.view"), h.notes)
	rg.GET("/support", middleware.RequirePerm("support.manage"), h.tickets)
	rg.POST("/support/:id/reply", middleware.RequirePerm("support.manage"), h.reply)
}

// RegisterMe mounts customer self-service routes (CUSTOMER role only).
func (h *Handler) RegisterMe(rg *gin.RouterGroup) {
	rg.GET("", h.me)
	rg.PUT("", h.updateMe)
	rg.GET("/addresses", h.addresses)
	rg.POST("/addresses", h.addAddress)
	rg.PUT("/addresses/:id", h.updateAddress)
	rg.DELETE("/addresses/:id", h.deleteAddress)
	rg.GET("/orders", h.myOrders)
	rg.GET("/orders/:id", h.myOrder)
	rg.GET("/wishlist", h.wishlist)
	rg.POST("/wishlist", h.addWish)
	rg.DELETE("/wishlist/:productId", h.removeWish)
	rg.GET("/support", h.myTickets)
	rg.POST("/support", h.newTicket)
}

type summary struct {
	models.Customer
	OrdersCount int64      `json:"orders_count"`
	TotalSpent  float64    `json:"total_spent"`
	LastOrderAt *time.Time `json:"last_order_at"`
}

func (h *Handler) list(c *gin.Context) {
	page, per := httpx.Page(c, 25, 200)
	where, args := "WHERE 1=1", []any{}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		where += " AND (lower(c.first_name || ' ' || c.last_name) LIKE ? OR lower(c.email) LIKE ? OR c.phone LIKE ?)"
		args = append(args, like, like, like)
	}
	var total int64
	h.DB.Raw("SELECT count(*) FROM customers c "+where, args...).Scan(&total)
	out := []summary{}
	err := h.DB.Raw(`SELECT c.*, COUNT(o.id) AS orders_count, COALESCE(SUM(o.grand_total) FILTER (WHERE o.payment_status IN ('paid','partially_refunded')),0) AS total_spent,
	  MAX(o.placed_at) AS last_order_at FROM customers c LEFT JOIN orders o ON o.customer_id = c.id `+where+`
	  GROUP BY c.id ORDER BY MAX(o.placed_at) DESC NULLS LAST, c.id DESC LIMIT ? OFFSET ?`, append(args, per, (page-1)*per)...).Scan(&out).Error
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
	var cust models.Customer
	if err := h.DB.Preload("Addresses").First(&cust, id).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	var orders []models.Order
	h.DB.Preload("Items").Where("customer_id = ?", id).Order("placed_at DESC").Limit(100).Find(&orders)
	if !middleware.Current(c).Can("reports.financial") {
		for i := range orders {
			orders[i].CostTotal = 0
			for j := range orders[i].Items {
				orders[i].Items[j].UnitCost = 0
			}
		}
	}
	var tickets []models.SupportTicket
	h.DB.Where("customer_id = ?", id).Order("created_at DESC").Find(&tickets)
	httpx.OK(c, gin.H{"customer": cust, "orders": orders, "tickets": tickets})
}

func (h *Handler) notes(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r struct {
		Notes string `json:"notes" binding:"max=2000"`
	}
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.DB.Model(&models.Customer{}).Where("id = ?", id).Update("notes", r.Notes)
	httpx.OK(c, gin.H{"id": id, "notes": r.Notes})
}

func (h *Handler) tickets(c *gin.Context) {
	page, per := httpx.Page(c, 25, 100)
	q := h.DB.Model(&models.SupportTicket{}).Preload("Customer")
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	out := []models.SupportTicket{}
	total, err := httpx.Paginate(q.Order("status = 'open' DESC, created_at DESC"), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) reply(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r struct {
		Reply  string `json:"reply" binding:"required,max=4000"`
		Status string `json:"status" binding:"omitempty,oneof=answered closed open"`
	}
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if r.Status == "" {
		r.Status = "answered"
	}
	uid := c.GetInt64("user_id")
	if h.DB.Model(&models.SupportTicket{}).Where("id = ?", id).Updates(map[string]any{"reply": r.Reply, "status": r.Status, "replied_by": uid}).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	var t models.SupportTicket
	h.DB.First(&t, id)
	httpx.OK(c, t)
}

// ---- customer self-service ----

func (h *Handler) mine(c *gin.Context) (*models.Customer, error) {
	var cust models.Customer
	uid := c.GetInt64("user_id")
	if err := h.DB.Where("user_id = ?", uid).First(&cust).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		var u models.User
		if err := h.DB.First(&u, uid).Error; err != nil {
			return nil, err
		}
		cust = models.Customer{UserID: &uid, FirstName: u.FirstName, LastName: u.LastName, Email: u.Email, Phone: u.Phone}
		if err := h.DB.Create(&cust).Error; err != nil {
			return nil, err
		}
	}
	return &cust, nil
}

func (h *Handler) me(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.DB.Model(cust).Association("Addresses").Find(&cust.Addresses)
	httpx.OK(c, cust)
}

type profileReq struct {
	FirstName string `json:"first_name" binding:"required,max=100"`
	LastName  string `json:"last_name" binding:"max=100"`
	Phone     string `json:"phone" binding:"max=40"`
}

func (h *Handler) updateMe(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r profileReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	upd := map[string]any{"first_name": r.FirstName, "last_name": r.LastName, "phone": r.Phone}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(cust).Updates(upd).Error; err != nil {
			return err
		}
		return tx.Model(&models.User{}).Where("id = ?", c.GetInt64("user_id")).Updates(upd).Error
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.DB.First(cust, cust.ID)
	httpx.OK(c, cust)
}

func (h *Handler) addresses(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := []models.Address{}
	h.DB.Where("customer_id = ?", cust.ID).Order("is_default DESC, id").Find(&out)
	httpx.OK(c, out)
}

type addressReq struct {
	Label      string `json:"label" binding:"max=50"`
	Line1      string `json:"line1" binding:"required,max=255"`
	Line2      string `json:"line2" binding:"max=255"`
	City       string `json:"city" binding:"required,max=100"`
	State      string `json:"state" binding:"required,max=50"`
	PostalCode string `json:"postal_code" binding:"required,max=20"`
	IsDefault  bool   `json:"is_default"`
}

func (h *Handler) saveAddress(c *gin.Context, id int64) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r addressReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if r.Label == "" {
		r.Label = "Home"
	}
	a := models.Address{ID: id, CustomerID: cust.ID, Label: r.Label, Line1: r.Line1, Line2: r.Line2, City: r.City, State: r.State, PostalCode: r.PostalCode, Country: "US", IsDefault: r.IsDefault}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if id != 0 {
			var n int64
			tx.Model(&models.Address{}).Where("id = ? AND customer_id = ?", id, cust.ID).Count(&n)
			if n == 0 {
				return httpx.ErrNotFound
			}
		}
		var count int64
		tx.Model(&models.Address{}).Where("customer_id = ?", cust.ID).Count(&count)
		if count == 0 {
			a.IsDefault = true
		}
		if a.IsDefault {
			tx.Model(&models.Address{}).Where("customer_id = ?", cust.ID).Update("is_default", false)
		}
		if id != 0 {
			return tx.Omit("CreatedAt").Save(&a).Error
		}
		return tx.Create(&a).Error
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, a)
}

func (h *Handler) addAddress(c *gin.Context) { h.saveAddress(c, 0) }
func (h *Handler) updateAddress(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.saveAddress(c, id)
}

func (h *Handler) deleteAddress(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.DB.Where("id = ? AND customer_id = ?", id, cust.ID).Delete(&models.Address{}).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	httpx.OK(c, gin.H{"deleted": id})
}

func hideCost(o *models.Order) {
	o.CostTotal = 0
	for i := range o.Items {
		o.Items[i].UnitCost = 0
	}
}

func (h *Handler) myOrders(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page, per := httpx.Page(c, 20, 100)
	out := []models.Order{}
	total, err := httpx.Paginate(h.DB.Model(&models.Order{}).Preload("Items").Where("customer_id = ?", cust.ID).Order("placed_at DESC"), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	for i := range out {
		hideCost(&out[i])
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) myOrder(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var o models.Order
	if err := h.DB.Preload("Items").Preload("Shipments").Preload("Refunds").Preload("Payments").Where("id = ? AND customer_id = ?", id, cust.ID).First(&o).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	hideCost(&o)
	httpx.OK(c, o)
}

func (h *Handler) wishlist(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := []models.WishlistItem{}
	h.DB.Preload("Product").Preload("Product.Images").Where("customer_id = ?", cust.ID).Order("created_at DESC").Find(&out)
	for i := range out {
		if out[i].Product != nil {
			out[i].Product.PurchasePrice = 0
		}
	}
	httpx.OK(c, out)
}

func (h *Handler) addWish(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r struct {
		ProductID int64 `json:"product_id" binding:"required"`
	}
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	err = h.DB.Exec(`INSERT INTO wishlist_items (customer_id, product_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, cust.ID, r.ProductID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			err = httpx.ErrNotFound
		}
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, gin.H{"product_id": r.ProductID})
}

func (h *Handler) removeWish(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	pid, err := httpx.ID(c, "productId")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.DB.Where("customer_id = ? AND product_id = ?", cust.ID, pid).Delete(&models.WishlistItem{})
	httpx.OK(c, gin.H{"removed": pid})
}

func (h *Handler) myTickets(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := []models.SupportTicket{}
	h.DB.Where("customer_id = ?", cust.ID).Order("created_at DESC").Find(&out)
	httpx.OK(c, out)
}

func (h *Handler) newTicket(c *gin.Context) {
	cust, err := h.mine(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r struct {
		Subject string `json:"subject" binding:"required,max=200"`
		Message string `json:"message" binding:"required,max=4000"`
		OrderID *int64 `json:"order_id"`
	}
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if r.OrderID != nil {
		var n int64
		h.DB.Model(&models.Order{}).Where("id = ? AND customer_id = ?", *r.OrderID, cust.ID).Count(&n)
		if n == 0 {
			httpx.Fail(c, httpx.BadRequest("Unknown order"))
			return
		}
	}
	t := models.SupportTicket{CustomerID: &cust.ID, OrderID: r.OrderID, Subject: r.Subject, Message: r.Message, Status: "open"}
	if err := h.DB.Create(&t).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "support.ticket_created", "support_ticket", t.ID, nil)
	httpx.Created(c, t)
}
