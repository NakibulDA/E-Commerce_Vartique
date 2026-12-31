// Package pricing implements Vartique World's cart rules. It is the authoritative
// implementation; frontend/src/utils/pricing.js mirrors it for display only.
//
// Rules:
//   - Each product has a unit price (sale price if on promotion, else selling price).
//   - Magnets (promo group "magnet_b5g1"): buy 5, get 1 free — every 6th magnet is free.
//   - Value perfumes ("value_3for24"): mix & match, 1 for $9.99, 2 for $18, 3 for $24 (tiered per 3).
//   - Sales tax is charged on the discounted subtotal.
package pricing

import "math"

const (
	GroupMagnet = "magnet_b5g1"
	GroupValue  = "value_3for24"
)

type Line struct {
	ProductID int64
	Quantity  int
	UnitPrice float64 // price the customer pays per unit before cart promotions
	ListPrice float64 // regular selling price (for "you save")
	UnitCost  float64
	Group     string
}

type Result struct {
	Gross         float64 // sum of unit price × qty
	ListTotal     float64 // sum of list price × qty
	MagnetFree    int
	MagnetDisc    float64
	ValueDisc     float64
	DiscountTotal float64 // cart-level promotions (magnet + value)
	Subtotal      float64 // after cart promotions, before tax
	TaxRate       float64
	Tax           float64
	Total         float64
	Cost          float64
	LineDiscounts []float64 // promotion amount allocated to each line, same order as input
}

func cents(f float64) int64 { return int64(math.Round(f * 100)) }
func money(c int64) float64 { return float64(c) / 100 }

// ValueTierCents returns the price in cents for n value perfumes.
func ValueTierCents(n int) int64 {
	return int64(n/3)*2400 + []int64{0, 999, 1800}[n%3]
}

// Compute prices a cart. magnetPrice is the per-magnet price used for the free unit.
func Compute(lines []Line, taxRate float64) Result {
	var gross, list, cost int64
	magQ, valQ := 0, 0
	var valUnit int64 = 999
	var magUnit int64 = 699
	for _, l := range lines {
		gross += cents(l.UnitPrice) * int64(l.Quantity)
		list += cents(l.ListPrice) * int64(l.Quantity)
		cost += cents(l.UnitCost) * int64(l.Quantity)
		switch l.Group {
		case GroupMagnet:
			magQ += l.Quantity
			magUnit = cents(l.UnitPrice)
		case GroupValue:
			valQ += l.Quantity
			valUnit = cents(l.UnitPrice)
		}
	}
	free := magQ / 6
	magDisc := int64(free) * magUnit
	valDisc := int64(valQ)*valUnit - ValueTierCents(valQ)
	if valDisc < 0 {
		valDisc = 0
	}
	sub := gross - magDisc - valDisc
	tax := int64(math.Round(float64(sub) * taxRate))

	// Allocate promotion amounts to lines proportionally within each group (for line-level reporting).
	disc := make([]float64, len(lines))
	allocate(lines, disc, GroupMagnet, magDisc)
	allocate(lines, disc, GroupValue, valDisc)

	return Result{
		Gross: money(gross), ListTotal: money(list), MagnetFree: free, MagnetDisc: money(magDisc), ValueDisc: money(valDisc),
		DiscountTotal: money(magDisc + valDisc), Subtotal: money(sub), TaxRate: taxRate, Tax: money(tax), Total: money(sub + tax),
		Cost: money(cost), LineDiscounts: disc,
	}
}

func allocate(lines []Line, out []float64, group string, amount int64) {
	if amount == 0 {
		return
	}
	var base int64
	last := -1
	for i, l := range lines {
		if l.Group == group {
			base += cents(l.UnitPrice) * int64(l.Quantity)
			last = i
		}
	}
	if base == 0 {
		return
	}
	var used int64
	for i, l := range lines {
		if l.Group != group {
			continue
		}
		share := amount * cents(l.UnitPrice) * int64(l.Quantity) / base
		if i == last {
			share = amount - used
		}
		used += share
		out[i] = money(share)
	}
}
