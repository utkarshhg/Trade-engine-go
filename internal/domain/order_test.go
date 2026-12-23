package domain

import "testing"

func TestValidOrderRequest(t *testing.T) {

	req := OrderRequest{
		Symbol:   "ABC",
		Side:     "BUY",
		Quantity: 10,
		Price:    100,
	}

	err := req.Validate()

	if err != nil {
		t.Errorf("expected valid order, got %v", err)
	}
}
