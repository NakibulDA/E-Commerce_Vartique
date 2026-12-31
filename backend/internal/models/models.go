// Package models defines the GORM models that map to the PostgreSQL schema in /migrations.
// The schema itself is owned by SQL migrations; GORM is only used for queries.
package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID          int64        `json:"id" gorm:"primaryKey"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Permission struct {
	ID          int64  `json:"id" gorm:"primaryKey"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type User struct {
	ID           int64          `json:"id" gorm:"primaryKey"`
	Email        string         `json:"email"`
	PasswordHash string         `json:"-"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Phone        string         `json:"phone"`
	RoleID       int64          `json:"role_id"`
	Role         *Role          `json:"role,omitempty"`
	IsActive     bool           `json:"is_active"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type RefreshToken struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	UserAgent string
	CreatedAt time.Time
}

type Customer struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	UserID    *int64    `json:"user_id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Notes     string    `json:"notes"`
	Addresses []Address `json:"addresses,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Address struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	CustomerID int64     `json:"customer_id"`
	Label      string    `json:"label"`
	Line1      string    `json:"line1"`
	Line2      string    `json:"line2"`
	City       string    `json:"city"`
	State      string    `json:"state"`
	PostalCode string    `json:"postal_code"`
	Country    string    `json:"country"`
	IsDefault  bool      `json:"is_default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Category struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	ParentID  *int64    `json:"parent_id"`
	Parent    *Category `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Category) TableName() string { return "product_categories" }

type Supplier struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	ContactName string    `json:"contact_name"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	Address     string    `json:"address"`
	Notes       string    `json:"notes"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Product struct {
	ID                int64          `json:"id" gorm:"primaryKey"`
	SKU               string         `json:"sku" gorm:"column:sku"`
	Barcode           *string        `json:"barcode"`
	Name              string         `json:"name"`
	Slug              string         `json:"slug"`
	Description       string         `json:"description"`
	CategoryID        int64          `json:"category_id"`
	Category          *Category      `json:"category,omitempty"`
	SupplierID        *int64         `json:"supplier_id"`
	Brand             string         `json:"brand"`
	PurchasePrice     float64        `json:"purchase_price"`
	SellingPrice      float64        `json:"selling_price"`
	SalePrice         *float64       `json:"sale_price"`
	IsDubai           bool           `json:"is_dubai"`
	PromoGroup        string         `json:"promo_group"`
	IsListed          bool           `json:"is_listed"`
	TrackInventory    bool           `json:"track_inventory"`
	Status            string         `json:"status"`
	LowStockThreshold int            `json:"low_stock_threshold"`
	Images            []ProductImage `json:"images,omitempty"`
	Variants          []Variant      `json:"variants,omitempty"`
	Stock             *int           `json:"stock,omitempty" gorm:"-"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"-" gorm:"index"`
}

// Price is the price a customer pays before cart-level promotions.
func (p *Product) Price() float64 {
	if p.SalePrice != nil && *p.SalePrice < p.SellingPrice {
		return *p.SalePrice
	}
	return p.SellingPrice
}

type Variant struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	ProductID    int64     `json:"product_id"`
	SKU          string    `json:"sku" gorm:"column:sku"`
	Name         string    `json:"name"`
	SellingPrice *float64  `json:"selling_price"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Variant) TableName() string { return "product_variants" }

type ProductImage struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	ProductID int64     `json:"product_id"`
	URL       string    `json:"url" gorm:"column:url"`
	Alt       string    `json:"alt"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

type Inventory struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	ProductID int64     `json:"product_id"`
	Product   *Product  `json:"product,omitempty"`
	VariantID *int64    `json:"variant_id"`
	Location  string    `json:"location"`
	Quantity  int       `json:"quantity"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Inventory) TableName() string { return "inventory" }

type InventoryTransaction struct {
	ID             int64     `json:"id" gorm:"primaryKey"`
	InventoryID    int64     `json:"inventory_id"`
	ProductID      int64     `json:"product_id"`
	Product        *Product  `json:"product,omitempty"`
	Type           string    `json:"type"`
	QuantityChange int       `json:"quantity_change"`
	QuantityAfter  int       `json:"quantity_after"`
	UnitCost       *float64  `json:"unit_cost"`
	SupplierID     *int64    `json:"supplier_id"`
	ReferenceType  string    `json:"reference_type"`
	ReferenceID    *int64    `json:"reference_id"`
	Note           string    `json:"note"`
	CreatedBy      *int64    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
}

type TaxRate struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" binding:"required"`
	Region    string    `json:"region"`
	Rate      float64   `json:"rate" binding:"gte=0,lt=1"`
	IsDefault bool      `json:"is_default"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Order struct {
	ID                int64       `json:"id" gorm:"primaryKey"`
	OrderNumber       string      `json:"order_number"`
	CustomerID        *int64      `json:"customer_id"`
	Customer          *Customer   `json:"customer,omitempty"`
	UserID            *int64      `json:"user_id"`
	Channel           string      `json:"channel"`
	Status            string      `json:"status"`
	PaymentStatus     string      `json:"payment_status"`
	FulfillmentMethod string      `json:"fulfillment_method"`
	FulfillmentStatus string      `json:"fulfillment_status"`
	ContactName       string      `json:"contact_name"`
	ContactEmail      string      `json:"contact_email"`
	ContactPhone      string      `json:"contact_phone"`
	ShipLine1         string      `json:"ship_line1"`
	ShipLine2         string      `json:"ship_line2"`
	ShipCity          string      `json:"ship_city"`
	ShipState         string      `json:"ship_state"`
	ShipPostalCode    string      `json:"ship_postal_code"`
	Subtotal          float64     `json:"subtotal"`
	DiscountTotal     float64     `json:"discount_total"`
	TaxRate           float64     `json:"tax_rate"`
	TaxTotal          float64     `json:"tax_total"`
	ShippingTotal     float64     `json:"shipping_total"`
	GrandTotal        float64     `json:"grand_total"`
	CostTotal         float64     `json:"cost_total,omitempty"`
	IdempotencyKey    *string     `json:"-"`
	Notes             string      `json:"notes"`
	Items             []OrderItem `json:"items,omitempty"`
	Payments          []Payment   `json:"payments,omitempty"`
	Shipments         []Shipment  `json:"shipments,omitempty"`
	Refunds           []Refund    `json:"refunds,omitempty"`
	PlacedAt          time.Time   `json:"placed_at"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID           int64   `json:"id" gorm:"primaryKey"`
	OrderID      int64   `json:"order_id"`
	ProductID    int64   `json:"product_id"`
	VariantID    *int64  `json:"variant_id"`
	SKU          string  `json:"sku" gorm:"column:sku"`
	Name         string  `json:"name"`
	Quantity     int     `json:"quantity"`
	UnitPrice    float64 `json:"unit_price"`
	ListPrice    float64 `json:"list_price"`
	UnitCost     float64 `json:"unit_cost,omitempty"`
	LineDiscount float64 `json:"line_discount"`
	LineTotal    float64 `json:"line_total"`
}

type Payment struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	OrderID     int64     `json:"order_id"`
	Provider    string    `json:"provider"`
	ProviderRef string    `json:"provider_ref"`
	Method      string    `json:"method"`
	Amount      float64   `json:"amount"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Shipment struct {
	ID             int64      `json:"id" gorm:"primaryKey"`
	OrderID        int64      `json:"order_id"`
	Method         string     `json:"method"`
	Carrier        string     `json:"carrier"`
	TrackingNumber string     `json:"tracking_number"`
	Status         string     `json:"status"`
	ShippedAt      *time.Time `json:"shipped_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Refund struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	OrderID   int64     `json:"order_id"`
	PaymentID *int64    `json:"payment_id"`
	Amount    float64   `json:"amount"`
	Reason    string    `json:"reason"`
	Restock   bool      `json:"restock"`
	Status    string    `json:"status"`
	CreatedBy *int64    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type Sale struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	OrderID     *int64    `json:"order_id"`
	Order       *Order    `json:"order,omitempty"`
	Channel     string    `json:"channel"`
	CustomerID  *int64    `json:"customer_id"`
	SoldBy      *int64    `json:"sold_by"`
	Subtotal    float64   `json:"subtotal"`
	TaxTotal    float64   `json:"tax_total"`
	GrandTotal  float64   `json:"grand_total"`
	CostTotal   float64   `json:"cost_total"`
	GrossProfit float64   `json:"gross_profit"`
	SoldAt      time.Time `json:"sold_at"`
}

type Expense struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Category    string    `json:"category" binding:"required,max=50"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount" binding:"gte=0"`
	IncurredOn  string    `json:"incurred_on" gorm:"type:date"`
	CreatedBy   *int64    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

type WishlistItem struct {
	CustomerID int64     `json:"customer_id" gorm:"primaryKey"`
	ProductID  int64     `json:"product_id" gorm:"primaryKey"`
	Product    *Product  `json:"product,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type SupportTicket struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	CustomerID *int64    `json:"customer_id"`
	Customer   *Customer `json:"customer,omitempty"`
	OrderID    *int64    `json:"order_id"`
	Subject    string    `json:"subject"`
	Message    string    `json:"message"`
	Status     string    `json:"status"`
	Reply      string    `json:"reply"`
	RepliedBy  *int64    `json:"replied_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID        int64           `json:"id" gorm:"primaryKey"`
	UserID    *int64          `json:"user_id"`
	User      *User           `json:"user,omitempty"`
	Action    string          `json:"action"`
	Entity    string          `json:"entity"`
	EntityID  *int64          `json:"entity_id"`
	Details   json.RawMessage `json:"details" gorm:"type:jsonb"`
	IP        string          `json:"ip" gorm:"column:ip"`
	CreatedAt time.Time       `json:"created_at"`
}

type StoreSetting struct {
	Key       string          `json:"key" gorm:"primaryKey"`
	Value     json.RawMessage `json:"value" gorm:"type:jsonb"`
	UpdatedBy *int64          `json:"updated_by"`
	UpdatedAt time.Time       `json:"updated_at"`
}
