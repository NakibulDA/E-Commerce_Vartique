// Package inventory owns stock levels. All stock changes go through Move, which locks the
// inventory row (SELECT … FOR UPDATE) so concurrent orders can never oversell.
package inventory

import (
	"fmt"
	"net/http"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/httpx"
	"github.com/NakibulDA/E-Commerce_Vartique/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MoveInput struct {
	ProductID     int64
	VariantID     *int64
	Location      string
	Delta         int // positive adds stock, negative removes it
	Type          string
	UnitCost      *float64
	SupplierID    *int64
	ReferenceType string
	ReferenceID   *int64
	Note          string
	UserID        *int64
}

// ErrInsufficient is returned when a move would make stock negative.
func ErrInsufficient(name string, have int) *httpx.AppError {
	return &httpx.AppError{Status: http.StatusConflict, Code: "insufficient_stock",
		Message: fmt.Sprintf("Only %d left in stock for %s", have, name), Details: map[string]any{"available": have}}
}

// Move changes stock inside the caller's transaction and records an inventory transaction.
func Move(tx *gorm.DB, in MoveInput) (*models.Inventory, error) {
	if in.Location == "" {
		in.Location = "store"
	}
	var inv models.Inventory
	q := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("product_id = ? AND location = ?", in.ProductID, in.Location)
	if in.VariantID != nil {
		q = q.Where("variant_id = ?", *in.VariantID)
	} else {
		q = q.Where("variant_id IS NULL")
	}
	err := q.First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		if in.Delta < 0 {
			return nil, ErrInsufficient(productName(tx, in.ProductID), 0)
		}
		inv = models.Inventory{ProductID: in.ProductID, VariantID: in.VariantID, Location: in.Location}
		if err := tx.Create(&inv).Error; err != nil {
			return nil, err
		}
		// Re-select with a lock so the row is protected for the rest of the transaction.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inv, inv.ID).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if inv.Quantity+in.Delta < 0 {
		return nil, ErrInsufficient(productName(tx, in.ProductID), inv.Quantity)
	}
	inv.Quantity += in.Delta
	if err := tx.Model(&inv).Updates(map[string]any{"quantity": inv.Quantity, "updated_at": gorm.Expr("now()")}).Error; err != nil {
		return nil, err
	}
	t := models.InventoryTransaction{InventoryID: inv.ID, ProductID: in.ProductID, Type: in.Type, QuantityChange: in.Delta, QuantityAfter: inv.Quantity,
		UnitCost: in.UnitCost, SupplierID: in.SupplierID, ReferenceType: in.ReferenceType, ReferenceID: in.ReferenceID, Note: in.Note, CreatedBy: in.UserID}
	return &inv, tx.Create(&t).Error
}

func productName(tx *gorm.DB, id int64) string {
	var n string
	tx.Raw(`SELECT name FROM products WHERE id = ?`, id).Scan(&n)
	return n
}
