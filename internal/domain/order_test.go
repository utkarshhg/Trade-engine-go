package domain

import "testing"

func TestOrderRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     OrderRequest
		wantErr bool
	}{
		{"valid buy", OrderRequest{"ABC", "BUY", 10, 100}, false},
		{"valid sell", OrderRequest{"ABC", "SELL", 10, 100}, false},
		{"minimum values", OrderRequest{"ABC", "BUY", 1, 1}, false},
		{"maximum values", OrderRequest{"ABC", "SELL", 1_000_000, 1_000_000}, false},
		{"wrong symbol", OrderRequest{"XYZ", "BUY", 10, 100}, true},
		{"wrong side", OrderRequest{"ABC", "HOLD", 10, 100}, true},
		{"negative quantity", OrderRequest{"ABC", "BUY", -1, 100}, true},
		{"zero quantity", OrderRequest{"ABC", "BUY", 0, 100}, true},
		{"quantity too high", OrderRequest{"ABC", "BUY", 1_000_001, 100}, true},
		{"negative price", OrderRequest{"ABC", "SELL", 10, -1}, true},
		{"zero price", OrderRequest{"ABC", "SELL", 10, 0}, true},
		{"price too high", OrderRequest{"ABC", "SELL", 10, 1_000_001}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() returned %v, wantErr = %t", err, tc.wantErr)
			}
		})
	}
}

func TestNewOrder(t *testing.T) {
	for _, side := range []string{"BUY", "SELL"} {
		t.Run(side, func(t *testing.T) {
			req := OrderRequest{Symbol: "ABC", Side: side, Quantity: 10, Price: 100}
			got, err := NewOrder(req, "user-1", "order-42", 7)
			if err != nil {
				t.Fatalf("NewOrder() returned an unexpected error: %v", err)
			}
			want := Order{
				ID:           "order-42",
				UserID:       "user-1",
				Symbol:       "ABC",
				Side:         side,
				Quantity:     10,
				RemainingQty: 10,
				Price:        100,
				Sequence:     7,
			}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestNewOrderRejectsInvalidPrice(t *testing.T) {
	req := OrderRequest{Symbol: "ABC", Side: "BUY", Quantity: 10, Price: 0}
	got, err := NewOrder(req, "user-1", "order-42", 7)
	if err == nil {
		t.Fatal("expected an error for zero price")
	}
	if got != (Order{}) {
		t.Errorf("expected an empty order, got %+v", got)
	}
}

func TestApplyFill(t *testing.T) {

	order := Order{
		Quantity:     64,
		RemainingQty: 64,
	}
	err := order.ApplyFill(30)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)

	}
	if order.RemainingQty != 34 {
		t.Errorf("expected 70, got %d", order.RemainingQty)
	}
}
