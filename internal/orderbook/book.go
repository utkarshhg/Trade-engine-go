package orderbook

import (
	"errors"
	"slices"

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

// order book mai add karna bids/asks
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


//  Best ask function  highest purchasing  price

func (book *OrderBook) BestBid() *domain.Order {
	if len(book.bids) == 0 {
		return nil
	}
    // var best *domain.Order = book.asks[0]  we can also write like this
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

//  Best ask function  least selling price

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

func removeOrder(orders []*domain.Order, index int) []*domain.Order {
    return slices.Delete(orders, index, index+1)
}

func (book *OrderBook) CancelOrder(orderID, userID string) error {

    for i, order := range book.asks {
        if order.ID == orderID && order.UserID == userID {

            if order.IsFilled() {
                return errors.New("order already filled")
            }

            book.asks = removeOrder(book.asks, i)
            return nil
        }
    }

    for i, order := range book.bids {
        if order.ID == orderID && order.UserID == userID {

            if order.IsFilled() {
                return errors.New("order already filled")
            }

            book.bids = removeOrder(book.bids, i)
            return nil
        }
    }

    return errors.New("order not found or unauthorized")
}

func (book * OrderBook) RemoveFilledOrder(orderID string) error{

	for i, order := range book.asks {
    if order.ID != orderID {
        continue
    }

    if !order.IsFilled() {
        return errors.New("order is not filled")
    }

    book.asks = removeOrder(book.asks, i)
    return nil
}
for i, order := range book.bids {
    if order.ID != orderID {
        continue
    }

    if !order.IsFilled() {
        return errors.New("order is not filled")
    }

    book.bids = removeOrder(book.bids, i)
    return nil
}
    return errors.New("order not found")


}