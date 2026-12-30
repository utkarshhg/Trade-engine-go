package domain

import "errors"

type OrderRequest struct {
	Symbol   string
	Side     string
	Quantity int64
	Price    int64
}

func (req OrderRequest) Validate() error {

	if req.Symbol != "ABC" {
		return errors.New("symbol is invalid")
	}

	if req.Side != "BUY" && req.Side != "SELL" {
		return errors.New("side is invalid")
	}

	if req.Quantity < 1 || req.Quantity > 1_000_000 {
		return errors.New("quantity out of range")
	}

	if req.Price < 1 || req.Price > 1_000_000 {
		return errors.New("price out of range")
	}

	return nil
}

// Internal order maintained by the engine
type Order struct {
	ID           string
	UserID       string
	Symbol       string
	Side         string
	Quantity     int64
	RemainingQty int64
	Price        int64
	Sequence     uint64
}

// Constructor for creating an order
func NewOrder(req OrderRequest, userID, id string,
	sequence uint64) (Order, error) {

	if err := req.Validate(); err != nil {
		return Order{}, err
	}

	return Order{
		ID:           id,
		UserID:       userID,
		Symbol:       req.Symbol,
		Side:         req.Side,
		Quantity:     req.Quantity,
		RemainingQty: req.Quantity,
		Price:        req.Price,
		Sequence:     sequence,
	}, nil
}

func (o *Order) ApplyFill(Quantity int64) error {

	if Quantity <= 0 {

		return errors.New("fill quantity must be positive")
	}

	if Quantity > o.RemainingQty {

		return errors.New("fill quantity exceeds remaining quantity")

	}

	o.RemainingQty = o.RemainingQty - Quantity

	return nil

}

func (o Order) IsFilled() bool {
	if o.RemainingQty == 0 {
		return true
	}

	return false

}

func (o Order) FilledQuantity() int64 {

	return o.Quantity - o.RemainingQty

}
