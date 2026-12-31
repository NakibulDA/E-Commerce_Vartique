package inventory

import (
	"errors"
	"strings"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct{ DB *gorm.DB }

func (h *Handler) Register(rg *gin.RouterGroup) {
	view := middleware.RequirePerm("inventory.view")
	rg.GET("/inventory", view, h.list)
	rg.GET("/inventory/low-stock", view, h.lowStock)
	rg.GET("/inventory/transactions", view, h.transactions)
	rg.GET("/inventory/valuation", middleware.RequirePerm("reports.financial"), h.valuation)
	rg.POST("/inventory/receive", middleware.RequirePerm("inventory.receive"), h.receive)
	rg.POST("/inventory/adjust", middleware.RequirePerm("inventory.adjust"), h.adjust)
	rg.POST("/inventory/damage", middleware.RequirePerm("inventory.adjust"), h.damage)
	rg.POST("/inventory/transfer", middleware.RequirePerm("inventory.transfer"), h.transfer)

	rg.GET("/suppliers", middleware.RequirePerm("suppliers.view", "suppliers.manage"), h.listSuppliers)
	rg.POST("/suppliers", middleware.RequirePerm("suppliers.manage"), h.createSupplier)
	rg.PUT("/suppliers/:id", middleware.RequirePerm("suppliers.manage"), h.updateSupplier)
	rg.DELETE("/suppliers/:id", middleware.RequirePerm("suppliers.manage"), h.deleteSupplier)
}

type stockRow struct {
	ID                int64   `json:"id"`
	ProductID         int64   `json:"product_id"`
	VariantID         *int64  `json:"variant_id"`
	SKU               string  `json:"sku"`
	Name              string  `json:"name"`
	Brand             string  `json:"brand"`
	Location          string  `json:"location"`
	Quantity          int     `json:"quantity"`
	LowStockThreshold int     `json:"low_stock_threshold"`
	Low               bool    `json:"low"`
	PurchasePrice     float64 `json:"purchase_price"`
	Price             float64 `json:"price"`
}

const stockSQL = `SELECT i.id, i.product_id, i.variant_id, p.sku, p.name, p.brand, i.location, i.quantity, p.low_stock_threshold,
  i.quantity <= p.low_stock_threshold AS low, p.purchase_price, COALESCE(p.sale_price, p.selling_price) AS price
  FROM inventory i JOIN products p ON p.id = i.product_id WHERE p.deleted_at IS NULL AND p.track_inventory`

func (h *Handler) list(c *gin.Context) {
	page, per := httpx.Page(c, 50, 500)
	where, args := "", []any{}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		where += " AND (lower(p.name) LIKE ? OR lower(p.sku) LIKE ?)"
		like := "%" + strings.ToLower(s) + "%"
		args = append(args, like, like)
	}
	if loc := c.Query("location"); loc != "" {
		where += " AND i.location = ?"
		args = append(args, loc)
	}
	if c.Query("low") == "true" {
		where += " AND i.quantity <= p.low_stock_threshold"
	}
	var total int64
	h.DB.Raw("SELECT count(*) FROM ("+stockSQL+where+") x", args...).Scan(&total)
	order := httpx.Sort(c, map[string]string{"quantity": "i.quantity", "name": "p.name", "sku": "p.sku"}, "p.name")
	rows := []stockRow{}
	if err := h.DB.Raw(stockSQL+where+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(args, per, (page-1)*per)...).Scan(&rows).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	if !middleware.Current(c).Can("products.view") {
		for i := range rows {
			rows[i].PurchasePrice = 0
		}
	}
	httpx.List(c, rows, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) lowStock(c *gin.Context) {
	rows := []stockRow{}
	h.DB.Raw(stockSQL + " AND i.quantity <= p.low_stock_threshold ORDER BY i.quantity, p.name LIMIT 200").Scan(&rows)
	httpx.OK(c, rows)
}

func (h *Handler) transactions(c *gin.Context) {
	page, per := httpx.Page(c, 50, 200)
	q := h.DB.Model(&models.InventoryTransaction{}).Preload("Product", func(db *gorm.DB) *gorm.DB { return db.Unscoped().Select("id, name, sku") })
	if pid := c.Query("product_id"); pid != "" {
		q = q.Where("product_id = ?", pid)
	}
	if t := c.Query("type"); t != "" {
		q = q.Where("type = ?", t)
	}
	if f := c.Query("from"); f != "" {
		q = q.Where("created_at >= ?", f)
	}
	if t := c.Query("to"); t != "" {
		q = q.Where("created_at < (?::date + 1)", t)
	}
	out := []models.InventoryTransaction{}
	total, err := httpx.Paginate(q.Order("created_at DESC, id DESC"), page, per, &out)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) valuation(c *gin.Context) {
	var v struct {
		Units       int64   `json:"units"`
		CostValue   float64 `json:"cost_value"`
		RetailValue float64 `json:"retail_value"`
		Products    int64   `json:"products"`
	}
	h.DB.Raw(`SELECT COALESCE(SUM(i.quantity),0) AS units, COALESCE(SUM(i.quantity * p.purchase_price),0) AS cost_value,
	  COALESCE(SUM(i.quantity * COALESCE(p.sale_price, p.selling_price)),0) AS retail_value, COUNT(DISTINCT p.id) AS products
	  FROM inventory i JOIN products p ON p.id = i.product_id WHERE p.deleted_at IS NULL AND p.status <> 'archived'`).Scan(&v)
	httpx.OK(c, v)
}

type moveReq struct {
	ProductID  int64    `json:"product_id" binding:"required"`
	VariantID  *int64   `json:"variant_id"`
	Location   string   `json:"location" binding:"max=50"`
	Quantity   int      `json:"quantity" binding:"required"`
	UnitCost   *float64 `json:"unit_cost" binding:"omitempty,gte=0"`
	SupplierID *int64   `json:"supplier_id"`
	Note       string   `json:"note" binding:"max=500"`
}

func (h *Handler) do(c *gin.Context, typ string, sign int, needPositive bool) {
	var r moveReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if needPositive && r.Quantity <= 0 {
		httpx.Fail(c, httpx.BadRequest("quantity must be greater than zero"))
		return
	}
	if typ == "adjustment" && strings.TrimSpace(r.Note) == "" {
		httpx.Fail(c, httpx.BadRequest("A note is required for stock adjustments"))
		return
	}
	uid := c.GetInt64("user_id")
	var inv *models.Inventory
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		inv, err = Move(tx, MoveInput{ProductID: r.ProductID, VariantID: r.VariantID, Location: r.Location, Delta: sign * r.Quantity, Type: typ,
			UnitCost: r.UnitCost, SupplierID: r.SupplierID, Note: r.Note, UserID: &uid, ReferenceType: "manual"})
		if err != nil {
			return err
		}
		// Receiving stock at a new cost updates the product's purchase price (latest cost).
		if typ == "receive" && r.UnitCost != nil {
			return tx.Model(&models.Product{}).Where("id = ?", r.ProductID).Update("purchase_price", httpx.R2(*r.UnitCost)).Error
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			err = httpx.BadRequest("Unknown product or supplier")
		}
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "inventory."+typ, "product", r.ProductID, r)
	httpx.OK(c, inv)
}

func (h *Handler) receive(c *gin.Context) { h.do(c, "receive", 1, true) }
func (h *Handler) damage(c *gin.Context)  { h.do(c, "damage", -1, true) }

// adjust sets a signed correction (e.g. -2 after a stock count).
func (h *Handler) adjust(c *gin.Context) { h.do(c, "adjustment", 1, false) }

type transferReq struct {
	ProductID int64  `json:"product_id" binding:"required"`
	VariantID *int64 `json:"variant_id"`
	From      string `json:"from" binding:"required,max=50"`
	To        string `json:"to" binding:"required,max=50,nefield=From"`
	Quantity  int    `json:"quantity" binding:"required,gt=0"`
	Note      string `json:"note" binding:"max=500"`
}

func (h *Handler) transfer(c *gin.Context) {
	var r transferReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	uid := c.GetInt64("user_id")
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		out, err := Move(tx, MoveInput{ProductID: r.ProductID, VariantID: r.VariantID, Location: r.From, Delta: -r.Quantity, Type: "transfer_out", Note: r.Note, UserID: &uid, ReferenceType: "transfer"})
		if err != nil {
			return err
		}
		_, err = Move(tx, MoveInput{ProductID: r.ProductID, VariantID: r.VariantID, Location: r.To, Delta: r.Quantity, Type: "transfer_in", Note: r.Note, UserID: &uid, ReferenceType: "transfer", ReferenceID: &out.ID})
		return err
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "inventory.transfer", "product", r.ProductID, r)
	httpx.OK(c, gin.H{"transferred": r.Quantity, "from": r.From, "to": r.To})
}

func (h *Handler) listSuppliers(c *gin.Context) {
	out := []models.Supplier{}
	q := h.DB.Order("name")
	if c.Query("active") == "true" {
		q = q.Where("is_active")
	}
	q.Find(&out)
	httpx.OK(c, out)
}

type supplierReq struct {
	Name        string `json:"name" binding:"required,max=150"`
	ContactName string `json:"contact_name" binding:"max=100"`
	Email       string `json:"email" binding:"omitempty,email"`
	Phone       string `json:"phone" binding:"max=40"`
	Address     string `json:"address"`
	Notes       string `json:"notes"`
	IsActive    *bool  `json:"is_active"`
}

func (h *Handler) createSupplier(c *gin.Context) {
	var r supplierReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	s := models.Supplier{Name: r.Name, ContactName: r.ContactName, Email: r.Email, Phone: r.Phone, Address: r.Address, Notes: r.Notes, IsActive: true}
	if err := h.DB.Create(&s).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "supplier.created", "supplier", s.ID, r)
	httpx.Created(c, s)
}

func (h *Handler) updateSupplier(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r supplierReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	upd := map[string]any{"name": r.Name, "contact_name": r.ContactName, "email": r.Email, "phone": r.Phone, "address": r.Address, "notes": r.Notes}
	if r.IsActive != nil {
		upd["is_active"] = *r.IsActive
	}
	if h.DB.Model(&models.Supplier{}).Where("id = ?", id).Updates(upd).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	var s models.Supplier
	h.DB.First(&s, id)
	httpx.OK(c, s)
}

func (h *Handler) deleteSupplier(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.DB.Model(&models.Supplier{}).Where("id = ?", id).Update("is_active", false)
	audit.Log(h.DB, c, "supplier.deactivated", "supplier", id, nil)
	httpx.OK(c, gin.H{"id": id, "is_active": false})
}
