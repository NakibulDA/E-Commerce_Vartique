// Package products implements the catalogue, categories, images and pricing changes.
package products

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/audit"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/middleware"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	DB        *gorm.DB
	UploadDir string
}

// View is the API representation of a product. Cost fields are only filled for staff with products.view.
type View struct {
	ID                int64                 `json:"id"`
	SKU               string                `json:"sku"`
	Barcode           *string               `json:"barcode,omitempty"`
	Name              string                `json:"name"`
	Slug              string                `json:"slug"`
	Description       string                `json:"description"`
	Brand             string                `json:"brand"`
	CategoryID        int64                 `json:"category_id"`
	CategoryName      string                `json:"category_name"`
	Department        string                `json:"department"`
	Price             float64               `json:"price"`
	CompareAtPrice    float64               `json:"compare_at_price,omitempty"`
	SellingPrice      float64               `json:"selling_price"`
	SalePrice         *float64              `json:"sale_price"`
	IsDubai           bool                  `json:"is_dubai"`
	PromoGroup        string                `json:"promo_group"`
	IsListed          bool                  `json:"is_listed"`
	TrackInventory    bool                  `json:"track_inventory"`
	Status            string                `json:"status"`
	Stock             *int                  `json:"stock"`
	LowStockThreshold int                   `json:"low_stock_threshold"`
	Images            []models.ProductImage `json:"images"`
	Variants          []models.Variant      `json:"variants,omitempty"`
	SupplierID        *int64                `json:"supplier_id,omitempty"`
	PurchasePrice     *float64              `json:"purchase_price,omitempty"`
	MarginPercent     *float64              `json:"margin_percent,omitempty"`
}

func toView(p *models.Product, staff bool, cats map[int64]models.Category) View {
	v := View{ID: p.ID, SKU: p.SKU, Barcode: p.Barcode, Name: p.Name, Slug: p.Slug, Description: p.Description, Brand: p.Brand,
		CategoryID: p.CategoryID, Price: p.Price(), SellingPrice: p.SellingPrice, SalePrice: p.SalePrice, IsDubai: p.IsDubai,
		PromoGroup: p.PromoGroup, IsListed: p.IsListed, TrackInventory: p.TrackInventory, Status: p.Status, Stock: p.Stock,
		LowStockThreshold: p.LowStockThreshold, Images: p.Images, Variants: p.Variants}
	if v.Images == nil {
		v.Images = []models.ProductImage{}
	}
	if p.Price() < p.SellingPrice {
		v.CompareAtPrice = p.SellingPrice
	}
	if c, ok := cats[p.CategoryID]; ok {
		v.CategoryName = c.Name
		v.Department = c.Slug
		if c.ParentID != nil {
			if parent, ok := cats[*c.ParentID]; ok {
				v.Department = parent.Slug
			}
		}
	}
	if staff {
		pp := p.PurchasePrice
		v.PurchasePrice = &pp
		v.SupplierID = p.SupplierID
		if price := p.Price(); price > 0 {
			m := httpx.R2((price - pp) / price * 100)
			v.MarginPercent = &m
		}
	}
	return v
}

func (h *Handler) categories() map[int64]models.Category {
	var cs []models.Category
	h.DB.Find(&cs)
	m := map[int64]models.Category{}
	for _, c := range cs {
		m[c.ID] = c
	}
	return m
}

func (h *Handler) attachStock(ps []models.Product) {
	if len(ps) == 0 {
		return
	}
	ids := make([]int64, len(ps))
	for i := range ps {
		ids[i] = ps[i].ID
	}
	var rows []struct {
		ProductID int64
		Qty       int
	}
	h.DB.Raw(`SELECT product_id, COALESCE(SUM(quantity),0) AS qty FROM inventory WHERE product_id IN ? GROUP BY product_id`, ids).Scan(&rows)
	m := map[int64]int{}
	for _, r := range rows {
		m[r.ProductID] = r.Qty
	}
	for i := range ps {
		if ps[i].TrackInventory {
			q := m[ps[i].ID]
			ps[i].Stock = &q
		}
	}
}

func isStaff(c *gin.Context) bool {
	p := middleware.Current(c)
	return p != nil && p.Role != "CUSTOMER" && p.Can("products.view")
}

// RegisterPublic mounts read-only catalogue routes (no auth required).
func (h *Handler) RegisterPublic(rg *gin.RouterGroup) {
	rg.GET("/products", h.list)
	rg.GET("/products/:id", h.get)
	rg.GET("/categories", h.listCategories)
}

// RegisterStaff mounts write routes; permission checks are applied per route.
func (h *Handler) RegisterStaff(rg *gin.RouterGroup) {
	rg.POST("/products", middleware.RequirePerm("products.create"), h.create)
	rg.PUT("/products/:id", middleware.RequirePerm("products.update", "products.price"), h.update)
	rg.DELETE("/products/:id", middleware.RequirePerm("products.delete"), h.remove)
	rg.POST("/products/:id/images", middleware.RequirePerm("products.update"), h.addImage)
	rg.DELETE("/products/:id/images/:imageId", middleware.RequirePerm("products.update"), h.deleteImage)
	rg.POST("/products/:id/variants", middleware.RequirePerm("products.update"), h.addVariant)
	rg.POST("/categories", middleware.RequirePerm("categories.manage"), h.createCategory)
	rg.PUT("/categories/:id", middleware.RequirePerm("categories.manage"), h.updateCategory)
	rg.DELETE("/categories/:id", middleware.RequirePerm("categories.manage"), h.deleteCategory)
}

func (h *Handler) list(c *gin.Context) {
	staff := isStaff(c)
	page, per := httpx.Page(c, 48, 1000)
	q := h.DB.Model(&models.Product{}).Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order") })
	if !staff {
		q = q.Where("status = 'active'")
	} else if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if c.Query("include_hidden") != "true" && !staff {
		q = q.Where("is_listed")
	}
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("lower(name) LIKE ? OR lower(brand) LIKE ? OR lower(sku) LIKE ? OR barcode = ?", like, like, like, s)
	}
	if cat := c.Query("category"); cat != "" {
		q = q.Where("category_id IN (SELECT id FROM product_categories WHERE slug = ? OR parent_id = (SELECT id FROM product_categories WHERE slug = ?))", cat, cat)
	}
	if b := c.Query("brand"); b != "" {
		q = q.Where("brand = ?", b)
	}
	if c.Query("deals") == "true" {
		q = q.Where("sale_price IS NOT NULL AND sale_price < selling_price")
	}
	if v := c.Query("min_price"); v != "" {
		q = q.Where("COALESCE(sale_price, selling_price) >= ?", v)
	}
	if v := c.Query("max_price"); v != "" {
		q = q.Where("COALESCE(sale_price, selling_price) < ?", v)
	}
	if staff && c.Query("low_stock") == "true" {
		q = q.Where("track_inventory AND (SELECT COALESCE(SUM(quantity),0) FROM inventory i WHERE i.product_id = products.id) <= low_stock_threshold")
	}
	order := httpx.Sort(c, map[string]string{"price": "COALESCE(sale_price, selling_price)", "name": "name", "created_at": "created_at", "id": "id", "sku": "sku"}, "id ASC")
	var ps []models.Product
	total, err := httpx.Paginate(q.Order(order), page, per, &ps)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.attachStock(ps)
	cats := h.categories()
	out := make([]View, len(ps))
	for i := range ps {
		out[i] = toView(&ps[i], staff, cats)
	}
	httpx.List(c, out, httpx.Meta{Page: page, PerPage: per, Total: total})
}

func (h *Handler) load(id int64) (*models.Product, error) {
	var p models.Product
	err := h.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order") }).Preload("Variants").First(&p, id).Error
	if err != nil {
		return nil, err
	}
	ps := []models.Product{p}
	h.attachStock(ps)
	return &ps[0], nil
}

func (h *Handler) get(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	p, err := h.load(id)
	staff := isStaff(c)
	if err != nil || (!staff && p.Status != "active") {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	httpx.OK(c, toView(p, staff, h.categories()))
}

type productReq struct {
	SKU               *string  `json:"sku" binding:"omitempty,max=64"`
	Barcode           *string  `json:"barcode" binding:"omitempty,max=64"`
	Name              *string  `json:"name" binding:"omitempty,min=2,max=255"`
	Description       *string  `json:"description"`
	CategoryID        *int64   `json:"category_id"`
	SupplierID        *int64   `json:"supplier_id"`
	Brand             *string  `json:"brand" binding:"omitempty,max=100"`
	PurchasePrice     *float64 `json:"purchase_price" binding:"omitempty,gte=0"`
	SellingPrice      *float64 `json:"selling_price" binding:"omitempty,gte=0"`
	SalePrice         *float64 `json:"sale_price" binding:"omitempty,gte=0"`
	ClearSalePrice    bool     `json:"clear_sale_price"`
	IsDubai           *bool    `json:"is_dubai"`
	PromoGroup        *string  `json:"promo_group" binding:"omitempty,oneof='' magnet_b5g1 value_3for24"`
	IsListed          *bool    `json:"is_listed"`
	TrackInventory    *bool    `json:"track_inventory"`
	Status            *string  `json:"status" binding:"omitempty,oneof=active draft archived"`
	LowStockThreshold *int     `json:"low_stock_threshold" binding:"omitempty,gte=0"`
	InitialStock      int      `json:"initial_stock" binding:"gte=0"`
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string { return strings.Trim(slugRe.ReplaceAllString(strings.ToLower(s), "-"), "-") }

func (r *productReq) priceTouched() bool {
	return r.SellingPrice != nil || r.SalePrice != nil || r.ClearSalePrice || r.PurchasePrice != nil
}

func (h *Handler) create(c *gin.Context) {
	var r productReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if r.Name == nil || r.CategoryID == nil || r.SellingPrice == nil {
		httpx.Fail(c, httpx.BadRequest("name, category_id and selling_price are required"))
		return
	}
	if p := middleware.Current(c); !p.Can("products.price") && !p.Can("products.create") {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	p := models.Product{Name: *r.Name, CategoryID: *r.CategoryID, SellingPrice: httpx.R2(*r.SellingPrice), Status: "active", IsListed: true, TrackInventory: true, LowStockThreshold: 3}
	apply(&p, &r)
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if p.SKU == "" {
			var n int64
			tx.Raw(`SELECT COALESCE(MAX(id),0)+1 FROM products`).Scan(&n)
			p.SKU = fmt.Sprintf("VW-%04d", n)
		}
		p.Slug = slugify(p.Name) + "-" + strings.ToLower(p.SKU)
		if err := tx.Omit("Images", "Variants", "Category").Create(&p).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return httpx.Conflict("SKU or barcode already exists")
			}
			if errors.Is(err, gorm.ErrForeignKeyViolated) {
				return httpx.BadRequest("Unknown category or supplier")
			}
			return err
		}
		if !p.TrackInventory {
			return nil
		}
		inv := models.Inventory{ProductID: p.ID, Location: "store", Quantity: r.InitialStock}
		if err := tx.Create(&inv).Error; err != nil {
			return err
		}
		if r.InitialStock > 0 {
			uid := c.GetInt64("user_id")
			cost := p.PurchasePrice
			return tx.Create(&models.InventoryTransaction{InventoryID: inv.ID, ProductID: p.ID, Type: "receive", QuantityChange: r.InitialStock,
				QuantityAfter: r.InitialStock, UnitCost: &cost, SupplierID: p.SupplierID, Note: "Initial stock", CreatedBy: &uid}).Error
		}
		return nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "product.created", "product", p.ID, gin.H{"sku": p.SKU, "name": p.Name})
	out, _ := h.load(p.ID)
	httpx.Created(c, toView(out, true, h.categories()))
}

func apply(p *models.Product, r *productReq) {
	if r.SKU != nil {
		p.SKU = strings.TrimSpace(*r.SKU)
	}
	if r.Barcode != nil {
		b := strings.TrimSpace(*r.Barcode)
		if b == "" {
			p.Barcode = nil
		} else {
			p.Barcode = &b
		}
	}
	if r.Name != nil {
		p.Name = strings.TrimSpace(*r.Name)
	}
	if r.Description != nil {
		p.Description = *r.Description
	}
	if r.CategoryID != nil {
		p.CategoryID = *r.CategoryID
	}
	if r.SupplierID != nil {
		if *r.SupplierID == 0 {
			p.SupplierID = nil
		} else {
			p.SupplierID = r.SupplierID
		}
	}
	if r.Brand != nil {
		p.Brand = *r.Brand
	}
	if r.PurchasePrice != nil {
		p.PurchasePrice = httpx.R2(*r.PurchasePrice)
	}
	if r.SellingPrice != nil {
		p.SellingPrice = httpx.R2(*r.SellingPrice)
	}
	if r.SalePrice != nil {
		s := httpx.R2(*r.SalePrice)
		p.SalePrice = &s
	}
	if r.ClearSalePrice {
		p.SalePrice = nil
	}
	if r.IsDubai != nil {
		p.IsDubai = *r.IsDubai
	}
	if r.PromoGroup != nil {
		p.PromoGroup = *r.PromoGroup
	}
	if r.IsListed != nil {
		p.IsListed = *r.IsListed
	}
	if r.TrackInventory != nil {
		p.TrackInventory = *r.TrackInventory
	}
	if r.Status != nil {
		p.Status = *r.Status
	}
	if r.LowStockThreshold != nil {
		p.LowStockThreshold = *r.LowStockThreshold
	}
}

func (h *Handler) update(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r productReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	pr := middleware.Current(c)
	if r.priceTouched() && !pr.Can("products.price") {
		httpx.Fail(c, httpx.E(http.StatusForbidden, "forbidden", "You are not allowed to change prices"))
		return
	}
	nonPrice := r.SKU != nil || r.Barcode != nil || r.Name != nil || r.Description != nil || r.CategoryID != nil || r.SupplierID != nil ||
		r.Brand != nil || r.IsDubai != nil || r.PromoGroup != nil || r.IsListed != nil || r.TrackInventory != nil || r.Status != nil || r.LowStockThreshold != nil
	if nonPrice && !pr.Can("products.update") {
		httpx.Fail(c, httpx.ErrForbidden)
		return
	}
	var p models.Product
	if err := h.DB.First(&p, id).Error; err != nil {
		httpx.Fail(c, err)
		return
	}
	before := gin.H{"selling_price": p.SellingPrice, "sale_price": p.SalePrice, "purchase_price": p.PurchasePrice, "status": p.Status}
	apply(&p, &r)
	if p.SalePrice != nil && *p.SalePrice >= p.SellingPrice {
		httpx.Fail(c, httpx.BadRequest("Sale price must be lower than the selling price"))
		return
	}
	if err := h.DB.Omit("Images", "Variants", "Category", "CreatedAt").Save(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = httpx.Conflict("SKU or barcode already exists")
		}
		httpx.Fail(c, err)
		return
	}
	if p.TrackInventory {
		h.DB.Exec(`INSERT INTO inventory (product_id, location, quantity) SELECT ?, 'store', 0 WHERE NOT EXISTS (SELECT 1 FROM inventory WHERE product_id = ?)`, p.ID, p.ID)
	}
	action := "product.updated"
	if r.priceTouched() {
		action = "product.price_changed"
	}
	audit.Log(h.DB, c, action, "product", p.ID, gin.H{"before": before, "after": gin.H{"selling_price": p.SellingPrice, "sale_price": p.SalePrice, "purchase_price": p.PurchasePrice, "status": p.Status}})
	out, _ := h.load(p.ID)
	httpx.OK(c, toView(out, true, h.categories()))
}

// remove archives products that have order history and soft-deletes the rest.
func (h *Handler) remove(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var used int64
	h.DB.Raw(`SELECT count(*) FROM order_items WHERE product_id = ?`, id).Scan(&used)
	var res *gorm.DB
	if used > 0 {
		res = h.DB.Model(&models.Product{}).Where("id = ?", id).Update("status", "archived")
	} else {
		res = h.DB.Delete(&models.Product{}, id)
	}
	if res.Error != nil || res.RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	audit.Log(h.DB, c, "product.deleted", "product", id, gin.H{"archived": used > 0})
	httpx.OK(c, gin.H{"id": id, "archived": used > 0})
}

var allowedImg = map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp"}

// addImage accepts a multipart "file" (max 5 MB, jpg/png/webp) or a JSON {"url": "..."}.
func (h *Handler) addImage(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var url string
	if f, err := c.FormFile("file"); err == nil {
		ext := strings.ToLower(filepath.Ext(f.Filename))
		if _, ok := allowedImg[ext]; !ok || f.Size > 5<<20 {
			httpx.Fail(c, httpx.BadRequest("Image must be JPG, PNG or WebP and at most 5 MB"))
			return
		}
		fh, err := f.Open()
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		head := make([]byte, 512)
		n, _ := fh.Read(head)
		fh.Close()
		if ct := http.DetectContentType(head[:n]); !strings.HasPrefix(ct, "image/") {
			httpx.Fail(c, httpx.BadRequest("File is not an image"))
			return
		}
		b := make([]byte, 8)
		rand.Read(b)
		name := fmt.Sprintf("p%d-%s%s", id, hex.EncodeToString(b), ext)
		if err := os.MkdirAll(h.UploadDir, 0o755); err != nil {
			httpx.Fail(c, err)
			return
		}
		if err := c.SaveUploadedFile(f, filepath.Join(h.UploadDir, name)); err != nil {
			httpx.Fail(c, err)
			return
		}
		url = "/uploads/" + name
	} else {
		var body struct {
			URL string `json:"url" binding:"required,max=500"`
		}
		if err := httpx.Bind(c, &body); err != nil {
			httpx.Fail(c, err)
			return
		}
		url = body.URL
	}
	var next int
	h.DB.Raw(`SELECT COALESCE(MAX(sort_order)+1, 0) FROM product_images WHERE product_id = ?`, id).Scan(&next)
	img := models.ProductImage{ProductID: id, URL: url, SortOrder: next}
	if err := h.DB.Create(&img).Error; err != nil {
		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			err = httpx.ErrNotFound
		}
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, img)
}

func (h *Handler) deleteImage(c *gin.Context) {
	id, _ := httpx.ID(c, "id")
	imgID, err := httpx.ID(c, "imageId")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.DB.Where("id = ? AND product_id = ?", imgID, id).Delete(&models.ProductImage{}).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	httpx.OK(c, gin.H{"deleted": imgID})
}

type variantReq struct {
	SKU          string   `json:"sku" binding:"required,max=64"`
	Name         string   `json:"name" binding:"required,max=150"`
	SellingPrice *float64 `json:"selling_price" binding:"omitempty,gte=0"`
}

func (h *Handler) addVariant(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r variantReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	v := models.Variant{ProductID: id, SKU: r.SKU, Name: r.Name, SellingPrice: r.SellingPrice, IsActive: true}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&v).Error; err != nil {
			return err
		}
		return tx.Create(&models.Inventory{ProductID: id, VariantID: &v.ID, Location: "store"}).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = httpx.Conflict("SKU already exists")
		}
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, v)
}

func (h *Handler) listCategories(c *gin.Context) {
	var cs []models.Category
	h.DB.Order("COALESCE(parent_id, id), parent_id NULLS FIRST, sort_order").Find(&cs)
	httpx.OK(c, cs)
}

type categoryReq struct {
	Name      string `json:"name" binding:"required,max=100"`
	Slug      string `json:"slug" binding:"max=100"`
	ParentID  *int64 `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
}

func (h *Handler) createCategory(c *gin.Context) {
	var r categoryReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if r.Slug == "" {
		r.Slug = slugify(r.Name)
	}
	cat := models.Category{Name: r.Name, Slug: r.Slug, ParentID: r.ParentID, SortOrder: r.SortOrder}
	if err := h.DB.Create(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = httpx.Conflict("Category slug already exists")
		}
		httpx.Fail(c, err)
		return
	}
	audit.Log(h.DB, c, "category.created", "category", cat.ID, r)
	httpx.Created(c, cat)
}

func (h *Handler) updateCategory(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var r categoryReq
	if err := httpx.Bind(c, &r); err != nil {
		httpx.Fail(c, err)
		return
	}
	if r.ParentID != nil && *r.ParentID == id {
		httpx.Fail(c, httpx.BadRequest("A category cannot be its own parent"))
		return
	}
	upd := map[string]any{"name": r.Name, "parent_id": r.ParentID, "sort_order": r.SortOrder}
	if r.Slug != "" {
		upd["slug"] = r.Slug
	}
	if h.DB.Model(&models.Category{}).Where("id = ?", id).Updates(upd).RowsAffected == 0 {
		httpx.Fail(c, httpx.ErrNotFound)
		return
	}
	var cat models.Category
	h.DB.First(&cat, id)
	httpx.OK(c, cat)
}

func (h *Handler) deleteCategory(c *gin.Context) {
	id, err := httpx.ID(c, "id")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var n int64
	h.DB.Raw(`SELECT count(*) FROM products WHERE category_id = ? AND deleted_at IS NULL`, id).Scan(&n)
	if n > 0 {
		httpx.Fail(c, httpx.Conflict(fmt.Sprintf("Move the %d products in this category first", n)))
		return
	}
	h.DB.Delete(&models.Category{}, id)
	audit.Log(h.DB, c, "category.deleted", "category", id, nil)
	httpx.OK(c, gin.H{"deleted": id})
}
