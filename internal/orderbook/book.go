package orderbook

import (
	"errors"

	"github.com/utkarshhg/trade-engine-go/internal/domain"
)

// vector<Order*> bids;
// vector<Order*> asks;
type OrderBook struct {
	bids []*domain.Order
	asks []*domain.Order
}

func NewOrderBook() *OrderBook {

	return &OrderBook{}
}
func (book *OrderBook) AddOrder(order *domain.Order) error {

	if order == nil {
		return errors.New("order is empty")

	}
	if order.RemainingQty <= 0 {
		return errors.New("no remaining quantity")

	}
	if order.Side == "BUY" {
		book.bids = append(book.bids, order)

	} else if order.Side == "SELL" {
		book.asks = append(book.asks, order)

	} else {
		return errors.New("invalide side")

	}

	return nil
}

func (book *OrderBook) BestBid() *domain.Order {
	if len(book.bids) == 0 {
		return nil
	}

	best := book.bids[0]

	for _, order := range book.bids[1:] {
		if order.Price > best.Price {
			best = order
		} else if order.Price == best.Price {
			if order.Sequence < best.Sequence {
				best = order
			}
		}

	}

	return best
}

func (book *OrderBook) BestAsk() *domain.Order {
	if len(book.asks) == 0 {
		return nil
	}

	best := book.asks[0]

	for _, order := range book.asks[1:] {
		if order.Price < best.Price {
			best = order
		} else if order.Price == best.Price {
			if order.Sequence <best.Sequence {
				best = order
			}
		}

	}

	return best
}

