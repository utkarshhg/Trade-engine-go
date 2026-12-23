package domain

import (
	"errors"
	"fmt"
)

type Order struct {
	ID           string
	UserID       string
	Symbol       string
	RemainingQty int64
	Sequence     uint64

	Side     string
	Quantity int64
	Price    int64
}

func NewOrder(req OrderRequest, userID string,
	id string, sequence uint64) (Order, error) {

	

		err:=req.Validate();
		if(err!=nil){

			return Order{},fmt.Errorf("invlaid order request by client")

		}




		return Order{
			ID:=id,
			userID:=userID,
			Symbol:=req.Symbol,
			Side:=req.Side,
			Price:=req.Price,
			Quantity:=req.quantity,
			RemainingQty:=req.RemainingQty,
			sequence:=sequence




		},nil;


}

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

	if req.Quantity < 1 || req.Quantity > 1000000 {
		return errors.New("quantity out of range")

	}

	return nil

}

func main() {

}
