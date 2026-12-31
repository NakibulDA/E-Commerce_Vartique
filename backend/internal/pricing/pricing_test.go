package pricing

import "testing"

func TestValueTier(t *testing.T) {
	cases := map[int]int64{0: 0, 1: 999, 2: 1800, 3: 2400, 4: 3399, 5: 4200, 6: 4800, 7: 5799}
	for n, want := range cases {
		if got := ValueTierCents(n); got != want {
			t.Errorf("ValueTierCents(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestMagnetBuy5Get1(t *testing.T) {
	r := Compute([]Line{{ProductID: 1, Quantity: 6, UnitPrice: 6.99, ListPrice: 6.99, Group: GroupMagnet}}, 0.06)
	if r.MagnetFree != 1 || r.Subtotal != 34.95 {
		t.Fatalf("6 magnets: free=%d subtotal=%.2f, want 1 and 34.95", r.MagnetFree, r.Subtotal)
	}
	if r.Tax != 2.10 || r.Total != 37.05 {
		t.Fatalf("tax=%.2f total=%.2f, want 2.10 and 37.05", r.Tax, r.Total)
	}
	r = Compute([]Line{{Quantity: 5, UnitPrice: 6.99, Group: GroupMagnet}}, 0)
	if r.MagnetFree != 0 || r.Subtotal != 34.95 {
		t.Fatalf("5 magnets should cost 34.95 with none free, got %.2f", r.Subtotal)
	}
}

func TestValueMixAndMatch(t *testing.T) {
	r := Compute([]Line{
		{ProductID: 1, Quantity: 2, UnitPrice: 9.99, Group: GroupValue},
		{ProductID: 2, Quantity: 1, UnitPrice: 9.99, Group: GroupValue},
	}, 0.06)
	if r.Subtotal != 24 || r.ValueDisc != 5.97 {
		t.Fatalf("3 value perfumes: subtotal=%.2f disc=%.2f, want 24.00 and 5.97", r.Subtotal, r.ValueDisc)
	}
	if r.LineDiscounts[0]+r.LineDiscounts[1] != 5.97 {
		t.Fatalf("allocated discounts must add up, got %v", r.LineDiscounts)
	}
}

func TestTaxOnDiscountedSubtotal(t *testing.T) {
	// Dubai perfume on sale ($44.99 list, $35.99 sale) plus one magnet.
	r := Compute([]Line{
		{Quantity: 1, UnitPrice: 35.99, ListPrice: 44.99, UnitCost: 20},
		{Quantity: 1, UnitPrice: 6.99, ListPrice: 6.99, UnitCost: 2, Group: GroupMagnet},
	}, 0.06)
	if r.Subtotal != 42.98 || r.Tax != 2.58 || r.Total != 45.56 || r.Cost != 22 {
		t.Fatalf("got subtotal=%.2f tax=%.2f total=%.2f cost=%.2f", r.Subtotal, r.Tax, r.Total, r.Cost)
	}
}
