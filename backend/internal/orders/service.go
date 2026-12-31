// Package orders implements checkout, order processing, payments, cancellations and refunds.
// Every state change that touches money or stock runs in a single database transaction.
package orders

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/inventory"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/payments"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/pricing"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/settings"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Service struct {
	DB  *gorm.DB
	Pay payments.Provider
}

type ItemInput struct {
	ProductID int64  `json:"product_id" binding:"required"`
	VariantID *int64 `json:"variant_id"`
	Quantity  int    `json:"quantity" binding:"required,gt=0,lte=100"`
}

type Contact struct {
	Name  string `json:"name" binding:"required,max=200"`
	Email string `json:"email" binding:"omitempty,email,max=255"`
	Phone string `json:"phone" binding:"required,max=40"`
}

type ShipTo struct {
	Line1      string `json:"line1" binding:"max=255"`
	Line2      string `json:"line2" binding:"max=255"`
	City       string `json:"city" binding:"max=100"`
	State      string `json:"state" binding:"max=50"`
	PostalCode string `json:"postal_code" binding:"max=20"`
}

type PlaceInput struct {
	Items             []ItemInput `json:"items" binding:"required,min=1,max=100,dive"`
	FulfillmentMethod string      `json:"fulfillment_method" binding:"required,oneof=pickup delivery"`
	Contact           Contact     `json:"contact" binding:"required"`
	Address           ShipTo      `json:"address"`
	Notes             string      `json:"notes" binding:"max=1000"`
	PayInStore        bool        `json:"pay_in_store"`
	PaymentMethod     string      `json:"payment_method" binding:"omitempty,oneof=cash card"` // in-store sales
	CustomerID        *int64      `json:"customer_id"`

	Channel        string `json:"-"`
	IdempotencyKey string `json:"-"`
	UserID         *int64 `json:"-"`
	SoldBy         *int64 `json:"-"`
}

type PlaceResult struct {
	Order   *models.Order    `json:"order"`
	Payment *payments.Intent `json:"payment,omitempty"`
	Reused  bool             `json:"reused"`
}

func cents(f float64) int64 { return int64(math.Round(f * 100)) }

// Quote prices a cart without placing an order (used by the checkout page).
func (s *Service) Quote(items []ItemInput) (*pricing.Result, error) {
	lines, _, err := s.lines(s.DB, merge(items))
	if err != nil {
		return nil, err
	}
	r := pricing.Compute(lines, settings.DefaultTaxRate(s.DB))
	return &r, nil
}

func merge(items []ItemInput) []ItemInput {
	type key struct {
		p int64
		v int64
	}
	m := map[key]int{}
	var order []key
	for _, it := range items {
		k := key{it.ProductID, 0}
		if it.VariantID != nil {
			k.v = *it.VariantID
		}
		if _, ok := m[k]; !ok {
			order = append(order, k)
		}
		m[k] += it.Quantity
	}
	out := make([]ItemInput, 0, len(order))
	for _, k := range order {
		it := ItemInput{ProductID: k.p, Quantity: m[k]}
		if k.v != 0 {
			v := k.v
			it.VariantID = &v
		}
		out = append(out, it)
	}
	return out
}

func (s *Service) lines(tx *gorm.DB, items []ItemInput) ([]pricing.Line, map[int64]*models.Product, error) {
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ProductID)
	}
	var ps []models.Product
	if err := tx.Preload("Variants").Where("id IN ? AND status = 'active'", ids).Find(&ps).Error; err != nil {
		return nil, nil, err
	}
	byID := map[int64]*models.Product{}
	for i := range ps {
		byID[ps[i].ID] = &ps[i]
	}
	lines := make([]pricing.Line, 0, len(items))
	for _, it := range items {
		p, ok := byID[it.ProductID]
		if !ok {
			return nil, nil, httpx.Unprocessable(fmt.Sprintf("Product %d is no longer available", it.ProductID))
		}
		unit, list := p.Price(), p.SellingPrice
		if it.VariantID != nil {
			found := false
			for _, v := range p.Variants {
				if v.ID == *it.VariantID && v.IsActive {
					found = true
					if v.SellingPrice != nil {
						unit, list = *v.SellingPrice, *v.SellingPrice
					}
				}
			}
			if !found {
				return nil, nil, httpx.Unprocessable("Selected option is no longer available for " + p.Name)
			}
		}
		lines = append(lines, pricing.Line{ProductID: p.ID, Quantity: it.Quantity, UnitPrice: unit, ListPrice: list, UnitCost: p.PurchasePrice, Group: p.PromoGroup})
	}
	return lines, byID, nil
}

// Place validates, prices and stores an order, reserving stock atomically.
func (s *Service) Place(ctx context.Context, in PlaceInput) (*PlaceResult, error) {
	if in.Channel == "" {
		in.Channel = "online"
	}
	items := merge(in.Items)
	res := &PlaceResult{}
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IdempotencyKey != "" {
			var existing models.Order
			if tx.Preload("Items").Preload("Payments").Where("idempotency_key = ?", in.IdempotencyKey).First(&existing).Error == nil {
				res.Order, res.Reused = &existing, true
				return nil
			}
		}
		lines, byID, err := s.lines(tx, items)
		if err != nil {
			return err
		}
		taxRate := settings.DefaultTaxRate(tx)
		pr := pricing.Compute(lines, taxRate)
		ship := settings.GetShipping(tx)
		if in.FulfillmentMethod == "delivery" {
			if !ship.LocalDeliveryEnabled {
				return httpx.Unprocessable("Local delivery is not available right now. Please choose store pickup.")
			}
			if pr.Subtotal <= ship.FreeDeliveryMin {
				return httpx.Unprocessable(fmt.Sprintf("Free local delivery is for orders over $%.0f. Add a little more, or choose pickup.", ship.FreeDeliveryMin))
			}
			a := in.Address
			if strings.TrimSpace(a.Line1) == "" || a.City == "" || a.State == "" || a.PostalCode == "" {
				return httpx.Unprocessable("A delivery address is required")
			}
		}
		custID, err := s.customer(tx, in)
		if err != nil {
			return err
		}
		var seq int64
		if err := tx.Raw(`SELECT nextval('order_number_seq')`).Scan(&seq).Error; err != nil {
			return err
		}
		o := models.Order{
			OrderNumber: fmt.Sprintf("VW%d", seq), CustomerID: custID, UserID: in.UserID, Channel: in.Channel,
			Status: "pending", PaymentStatus: "unpaid", FulfillmentMethod: in.FulfillmentMethod, FulfillmentStatus: "unfulfilled",
			ContactName: in.Contact.Name, ContactEmail: strings.ToLower(in.Contact.Email), ContactPhone: in.Contact.Phone,
			Subtotal: pr.Subtotal, DiscountTotal: pr.DiscountTotal, TaxRate: taxRate, TaxTotal: pr.Tax, GrandTotal: pr.Total, CostTotal: pr.Cost,
			Notes: in.Notes, PlacedAt: time.Now(),
		}
		if in.IdempotencyKey != "" {
			o.IdempotencyKey = &in.IdempotencyKey
		}
		if in.FulfillmentMethod == "delivery" {
			o.ShipLine1, o.ShipLine2, o.ShipCity, o.ShipState, o.ShipPostalCode = in.Address.Line1, in.Address.Line2, in.Address.City, in.Address.State, in.Address.PostalCode
			o.ShippingTotal = ship.DeliveryFee
			o.GrandTotal = httpx.R2(o.GrandTotal + ship.DeliveryFee)
		}
		if in.Channel == "in_store" {
			o.Status, o.PaymentStatus, o.FulfillmentStatus = "completed", "paid", "fulfilled"
		}
		if err := tx.Omit(clause.Associations).Create(&o).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return httpx.Conflict("This order was already submitted")
			}
			return err
		}
		// Lock stock rows in a consistent order to avoid deadlocks between concurrent checkouts.
		idx := make([]int, len(items))
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool { return items[idx[a]].ProductID < items[idx[b]].ProductID })
		oid := o.ID
		for _, i := range idx {
			it, p := items[i], byID[items[i].ProductID]
			if !p.TrackInventory {
				continue
			}
			if _, err := inventory.Move(tx, inventory.MoveInput{ProductID: p.ID, VariantID: it.VariantID, Delta: -it.Quantity, Type: "sale",
				ReferenceType: "order", ReferenceID: &oid, UserID: in.SoldBy, Note: o.OrderNumber}); err != nil {
				return err
			}
		}
		for i, l := range lines {
			p := byID[l.ProductID]
			oi := models.OrderItem{OrderID: o.ID, ProductID: p.ID, VariantID: items[i].VariantID, SKU: p.SKU, Name: p.Name, Quantity: l.Quantity,
				UnitPrice: l.UnitPrice, ListPrice: l.ListPrice, UnitCost: l.UnitCost, LineDiscount: pr.LineDiscounts[i],
				LineTotal: httpx.R2(l.UnitPrice*float64(l.Quantity) - pr.LineDiscounts[i])}
			if err := tx.Create(&oi).Error; err != nil {
				return err
			}
			o.Items = append(o.Items, oi)
		}
		if in.Channel == "in_store" {
			method := in.PaymentMethod
			if method == "" {
				method = "cash"
			}
			pay := models.Payment{OrderID: o.ID, Provider: "in_store", Method: method, Amount: o.GrandTotal, Currency: "USD", Status: "succeeded"}
			if err := tx.Create(&pay).Error; err != nil {
				return err
			}
			o.Payments = []models.Payment{pay}
			if err := recordSale(tx, &o, in.SoldBy); err != nil {
				return err
			}
		}
		res.Order = &o
		return nil
	})
	if err != nil || res.Reused || in.Channel == "in_store" || in.PayInStore {
		if err == nil && res.Reused {
			res.Payment = s.pendingIntent(res.Order)
		}
		return res, err
	}
	// Create the payment intent outside the stock transaction; the order already holds the stock.
	o := res.Order
	intent, err := s.Pay.CreateIntent(ctx, cents(o.GrandTotal), "USD", o.OrderNumber, "order-"+o.OrderNumber)
	if err != nil {
		slog.Error("payment intent failed", "order", o.OrderNumber, "err", err)
		_ = s.Cancel(context.Background(), o.ID, "Payment could not be started", nil, false)
		return nil, httpx.E(http.StatusBadGateway, "payment_unavailable", "We could not start the payment. Please try again or choose pay in store.")
	}
	pay := models.Payment{OrderID: o.ID, Provider: intent.Provider, ProviderRef: intent.ID, Method: "card", Amount: o.GrandTotal, Currency: "USD", Status: "pending"}
	s.DB.Create(&pay)
	s.DB.Model(o).Update("payment_status", "pending")
	o.PaymentStatus = "pending"
	o.Payments = []models.Payment{pay}
	res.Payment = intent
	return res, nil
}

func (s *Service) pendingIntent(o *models.Order) *payments.Intent {
	for _, p := range o.Payments {
		if p.Status == "pending" && p.Provider == s.Pay.Name() {
			return &payments.Intent{Provider: p.Provider, ID: p.ProviderRef, Status: "pending"}
		}
	}
	return nil
}

// customer resolves the customer for an order: the given id, the logged-in user's profile,
// or a guest record matched by email/phone (created if new).
func (s *Service) customer(tx *gorm.DB, in PlaceInput) (*int64, error) {
	if in.CustomerID != nil {
		var n int64
		tx.Raw(`SELECT count(*) FROM customers WHERE id = ?`, *in.CustomerID).Scan(&n)
		if n == 0 {
			return nil, httpx.BadRequest("Unknown customer")
		}
		return in.CustomerID, nil
	}
	var c models.Customer
	if in.UserID != nil && in.Channel == "online" {
		if tx.Where("user_id = ?", *in.UserID).First(&c).Error == nil {
			return &c.ID, nil
		}
	}
	email := strings.ToLower(strings.TrimSpace(in.Contact.Email))
	if email != "" && tx.Where("lower(email) = ?", email).Order("user_id NULLS LAST").First(&c).Error == nil {
		return &c.ID, nil
	}
	if email == "" && in.Contact.Phone != "" && tx.Where("phone = ? AND user_id IS NULL", in.Contact.Phone).First(&c).Error == nil {
		return &c.ID, nil
	}
	if in.Contact.Name == "" && email == "" {
		return nil, nil
	}
	first, last, _ := strings.Cut(strings.TrimSpace(in.Contact.Name), " ")
	c = models.Customer{FirstName: first, LastName: last, Email: email, Phone: in.Contact.Phone}
	if err := tx.Create(&c).Error; err != nil {
		return nil, err
	}
	return &c.ID, nil
}

func recordSale(tx *gorm.DB, o *models.Order, soldBy *int64) error {
	sale := models.Sale{OrderID: &o.ID, Channel: o.Channel, CustomerID: o.CustomerID, SoldBy: soldBy, Subtotal: o.Subtotal, TaxTotal: o.TaxTotal,
		GrandTotal: o.GrandTotal, CostTotal: o.CostTotal, GrossProfit: httpx.R2(o.Subtotal - o.CostTotal), SoldAt: time.Now()}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&sale).Error
}

func lockOrder(tx *gorm.DB, id int64) (*models.Order, error) {
	var o models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

// MarkPaid records a successful payment. It is idempotent (webhooks can be delivered more than once).
func (s *Service) MarkPaid(ctx context.Context, orderID int64, provider, ref, method string, amount float64, by *int64) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		o, err := lockOrder(tx, orderID)
		if err != nil {
			return err
		}
		if o.PaymentStatus == "paid" {
			return nil
		}
		if o.Status == "cancelled" || o.Status == "refunded" {
			return httpx.Conflict("This order was cancelled")
		}
		if amount > 0 && cents(amount) < cents(o.GrandTotal) {
			return httpx.Unprocessable("Payment amount is less than the order total")
		}
		var pay models.Payment
		q := tx.Where("order_id = ? AND provider = ?", o.ID, provider)
		if ref != "" {
			q = q.Where("provider_ref = ?", ref)
		}
		if q.First(&pay).Error == nil {
			tx.Model(&pay).Updates(map[string]any{"status": "succeeded", "updated_at": time.Now()})
		} else {
			if method == "" {
				method = "card"
			}
			if err := tx.Create(&models.Payment{OrderID: o.ID, Provider: provider, ProviderRef: ref, Method: method, Amount: o.GrandTotal, Currency: "USD", Status: "succeeded"}).Error; err != nil {
				return err
			}
		}
		status := o.Status
		if status == "pending" {
			status = "paid"
		}
		if err := tx.Model(o).Updates(map[string]any{"payment_status": "paid", "status": status}).Error; err != nil {
			return err
		}
		o.Status, o.PaymentStatus = status, "paid"
		return recordSale(tx, o, by)
	})
}

var flow = map[string][]string{
	"pending":    {"processing", "ready"},
	"paid":       {"processing", "ready", "shipped", "completed"},
	"processing": {"ready", "shipped", "completed"},
	"ready":      {"completed", "shipped"},
	"shipped":    {"delivered"},
	"delivered":  {"completed"},
}

// UpdateStatus moves an order through fulfillment.
func (s *Service) UpdateStatus(ctx context.Context, id int64, status, carrier, tracking string) (*models.Order, error) {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		o, err := lockOrder(tx, id)
		if err != nil {
			return err
		}
		ok := false
		for _, n := range flow[o.Status] {
			ok = ok || n == status
		}
		if !ok {
			return httpx.Unprocessable(fmt.Sprintf("Cannot change an order from %s to %s", o.Status, status))
		}
		if (status == "completed" || status == "delivered") && o.PaymentStatus != "paid" {
			return httpx.Unprocessable("Record the payment before completing this order")
		}
		if status == "shipped" && o.FulfillmentMethod != "delivery" {
			return httpx.Unprocessable("Pickup orders are marked ready, not shipped")
		}
		fs := map[string]string{"processing": "preparing", "ready": "ready", "shipped": "out_for_delivery", "delivered": "fulfilled", "completed": "fulfilled"}[status]
		now := time.Now()
		switch status {
		case "shipped":
			if err := tx.Create(&models.Shipment{OrderID: o.ID, Method: "local_delivery", Carrier: carrier, TrackingNumber: tracking, Status: "out_for_delivery", ShippedAt: &now}).Error; err != nil {
				return err
			}
		case "delivered":
			tx.Model(&models.Shipment{}).Where("order_id = ? AND status = 'out_for_delivery'", o.ID).Updates(map[string]any{"status": "delivered", "delivered_at": now})
		}
		return tx.Model(o).Updates(map[string]any{"status": status, "fulfillment_status": fs}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}

// Cancel releases reserved stock. Paid orders are refunded in full.
func (s *Service) Cancel(ctx context.Context, id int64, reason string, by *int64, requireOpen bool) error {
	var refundRef string
	var paid *models.Payment
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		o, err := lockOrder(tx, id)
		if err != nil {
			return err
		}
		switch o.Status {
		case "cancelled", "refunded":
			return httpx.Conflict("Order is already " + o.Status)
		case "shipped", "delivered", "completed":
			if requireOpen {
				return httpx.Unprocessable("Fulfilled orders cannot be cancelled. Use a refund/return instead.")
			}
		}
		if err := restock(tx, o, "cancel", by); err != nil {
			return err
		}
		status := "cancelled"
		if o.PaymentStatus == "paid" {
			var p models.Payment
			if tx.Where("order_id = ? AND status = 'succeeded'", o.ID).Order("id DESC").First(&p).Error == nil {
				paid = &p
				if p.Provider == s.Pay.Name() && p.ProviderRef != "" {
					if refundRef, err = s.Pay.Refund(ctx, p.ProviderRef, cents(o.GrandTotal)); err != nil {
						return httpx.E(http.StatusBadGateway, "refund_failed", "The refund could not be processed: "+err.Error())
					}
				}
			}
			if err := tx.Create(&models.Refund{OrderID: o.ID, PaymentID: idOf(paid), Amount: o.GrandTotal, Reason: "Cancelled: " + reason, Restock: true, Status: "completed", CreatedBy: by}).Error; err != nil {
				return err
			}
			if paid != nil {
				tx.Model(paid).Update("status", "refunded")
			}
			status = "refunded"
			tx.Model(o).Update("payment_status", "refunded")
			tx.Where("order_id = ?", o.ID).Delete(&models.Sale{})
		} else {
			tx.Model(&models.Payment{}).Where("order_id = ? AND status = 'pending'", o.ID).Update("status", "cancelled")
		}
		note := strings.TrimSpace(o.Notes + "\nCancelled: " + reason)
		return tx.Model(o).Updates(map[string]any{"status": status, "fulfillment_status": "unfulfilled", "notes": note}).Error
	})
	if err == nil && refundRef != "" {
		slog.Info("order refunded on cancel", "order", id, "refund", refundRef)
	}
	return err
}

func idOf(p *models.Payment) *int64 {
	if p == nil {
		return nil
	}
	return &p.ID
}

func restock(tx *gorm.DB, o *models.Order, typ string, by *int64) error {
	var items []models.OrderItem
	tx.Where("order_id = ?", o.ID).Order("product_id").Find(&items)
	for _, it := range items {
		var track bool
		tx.Raw(`SELECT track_inventory FROM products WHERE id = ?`, it.ProductID).Scan(&track)
		if !track {
			continue
		}
		oid := o.ID
		if _, err := inventory.Move(tx, inventory.MoveInput{ProductID: it.ProductID, VariantID: it.VariantID, Delta: it.Quantity, Type: typ,
			ReferenceType: "order", ReferenceID: &oid, UserID: by, Note: o.OrderNumber}); err != nil {
			return err
		}
	}
	return nil
}

type RefundInput struct {
	Amount  float64 `json:"amount" binding:"omitempty,gt=0"`
	Reason  string  `json:"reason" binding:"required,max=500"`
	Restock bool    `json:"restock"`
}

// Refund issues a full or partial refund (returns). Restocking returns all items to inventory.
func (s *Service) Refund(ctx context.Context, id int64, in RefundInput, by *int64) (*models.Refund, error) {
	var ref models.Refund
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		o, err := lockOrder(tx, id)
		if err != nil {
			return err
		}
		if o.PaymentStatus != "paid" && o.PaymentStatus != "partially_refunded" {
			return httpx.Unprocessable("Only paid orders can be refunded")
		}
		var refunded float64
		tx.Raw(`SELECT COALESCE(SUM(amount),0) FROM refunds WHERE order_id = ? AND status = 'completed'`, o.ID).Scan(&refunded)
		remaining := httpx.R2(o.GrandTotal - refunded)
		amount := in.Amount
		if amount == 0 {
			amount = remaining
		}
		amount = httpx.R2(amount)
		if cents(amount) > cents(remaining) || amount <= 0 {
			return httpx.Unprocessable(fmt.Sprintf("Refund cannot exceed the remaining $%.2f", remaining))
		}
		var p models.Payment
		hasPay := tx.Where("order_id = ? AND status IN ('succeeded','refunded')", o.ID).Order("id DESC").First(&p).Error == nil
		if hasPay && p.Provider == s.Pay.Name() && p.ProviderRef != "" {
			if _, err := s.Pay.Refund(ctx, p.ProviderRef, cents(amount)); err != nil {
				return httpx.E(http.StatusBadGateway, "refund_failed", "The refund could not be processed: "+err.Error())
			}
		}
		ref = models.Refund{OrderID: o.ID, Amount: amount, Reason: in.Reason, Restock: in.Restock, Status: "completed", CreatedBy: by}
		if hasPay {
			ref.PaymentID = &p.ID
		}
		if err := tx.Create(&ref).Error; err != nil {
			return err
		}
		if in.Restock {
			if err := restock(tx, o, "return", by); err != nil {
				return err
			}
		}
		full := cents(amount) == cents(remaining)
		upd := map[string]any{"payment_status": "partially_refunded"}
		if full {
			upd["payment_status"], upd["status"] = "refunded", "refunded"
			if in.Restock {
				upd["fulfillment_status"] = "returned"
			}
			if hasPay {
				tx.Model(&p).Update("status", "refunded")
			}
		}
		return tx.Model(o).Updates(upd).Error
	})
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

// Get loads an order with items, payments, shipments and refunds.
func (s *Service) Get(id int64) (*models.Order, error) {
	var o models.Order
	err := s.DB.Preload("Items").Preload("Payments").Preload("Shipments").Preload("Refunds").Preload("Customer").First(&o, id).Error
	return &o, err
}

// ReleaseStale cancels unpaid online card orders older than the given age so their stock returns to sale.
func (s *Service) ReleaseStale(ctx context.Context, age time.Duration) {
	var ids []int64
	s.DB.Raw(`SELECT id FROM orders WHERE channel = 'online' AND status = 'pending' AND payment_status = 'pending' AND placed_at < ?`, time.Now().Add(-age)).Scan(&ids)
	for _, id := range ids {
		if err := s.Cancel(ctx, id, "Payment not completed in time", nil, true); err != nil {
			slog.Warn("release stale order failed", "order", id, "err", err)
		}
	}
}
