package orderbook

import (
	"testing"

	"github.com/utkarshhg/trade-engine-go/internal/domain"
)

// Each call creates a fresh order. Tests can safely change its quantity.
func testOrder(id, userID, side string, price int64, seq uint64) *domain.Order {
	return &domain.Order{
		ID: id, UserID: userID, Symbol: "ABC", Side: side,
		Price: price, Sequence: seq, Quantity: 10, RemainingQty: 10,
	}
}

// Build a fresh book for each test. Insert ties out of sequence so that
// picking the first order at the best price would fail the priority tests.
func setupTestBook(t *testing.T) *OrderBook {
	t.Helper()
	book := NewOrderBook()
	orders := []*domain.Order{
		testOrder("B1", "u1", "BUY", 100, 1),
		testOrder("B3", "u3", "BUY", 105, 3),
		testOrder("B2", "u2", "BUY", 105, 2),
		testOrder("S1", "u4", "SELL", 115, 4),
		testOrder("S2", "u5", "SELL", 110, 6),
		testOrder("S3", "u6", "SELL", 110, 5),
	}
	for _, order := range orders {
		if err := book.AddOrder(order); err != nil {
			t.Fatalf("could not add %s: %v", order.ID, err)
		}
	}
	return book
}

// Check every remaining ID, including its side and position in the slice.
func checkIDs(t *testing.T, side string, orders []*domain.Order, want ...string) {
	t.Helper()
	if len(orders) != len(want) {
		t.Fatalf("%s: expected %d orders, got %d", side, len(want), len(orders))
	}
	for i, id := range want {
		if orders[i] == nil {
			t.Fatalf("%s[%d]: expected %s, got nil", side, i, id)
		}
		if orders[i].ID != id || orders[i].Side != side {
			t.Errorf("expected %s %s at index %d, got %+v", side, id, i, orders[i])
		}
	}
}

func TestAddBuyOrder(t *testing.T) {
	book := NewOrderBook()
	order := testOrder("B1", "u1", "BUY", 100, 1)
	if err := book.AddOrder(order); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, "BUY", book.bids, "B1")
	checkIDs(t, "SELL", book.asks)
	if book.bids[0] != order {
		t.Error("expected the original order pointer")
	}
}

func TestAddSellOrder(t *testing.T) {
	book := NewOrderBook()
	order := testOrder("S1", "u1", "SELL", 110, 1)
	if err := book.AddOrder(order); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, "BUY", book.bids)
	checkIDs(t, "SELL", book.asks, "S1")
}

func TestAddNilOrder(t *testing.T) {
	book := NewOrderBook()
	if err := book.AddOrder(nil); err == nil {
		t.Fatal("expected an error for a nil order")
	}
	checkIDs(t, "BUY", book.bids)
	checkIDs(t, "SELL", book.asks)
}

func TestAddInvalidOrder(t *testing.T) {
	for _, tc := range []struct {
		name      string
		side      string
		remaining int64
	}{
		{"zero remaining", "BUY", 0},
		{"negative remaining", "SELL", -1},
		{"unknown side", "ASK", 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			book := NewOrderBook()
			order := testOrder("O1", "u1", tc.side, 100, 1)
			order.RemainingQty = tc.remaining
			if err := book.AddOrder(order); err == nil {
				t.Fatal("expected invalid order to be rejected")
			}
			checkIDs(t, "BUY", book.bids)
			checkIDs(t, "SELL", book.asks)
		})
	}
}

func TestBestBid(t *testing.T) {
	book := setupTestBook(t)
	if best := book.BestBid(); best == nil || best.ID != "B2" {
		t.Fatalf("expected B2, got %+v", best)
	}
}

func TestBestAsk(t *testing.T) {
	book := setupTestBook(t)
	if best := book.BestAsk(); best == nil || best.ID != "S3" {
		t.Fatalf("expected S3, got %+v", best)
	}
}

func TestBestBidEmptyBook(t *testing.T) {
	if got := NewOrderBook().BestBid(); got != nil {
		t.Errorf("expected nil bid, got %+v", got)
	}
}

func TestBestAskEmptyBook(t *testing.T) {
	if got := NewOrderBook().BestAsk(); got != nil {
		t.Errorf("expected nil ask, got %+v", got)
	}
}

func TestCancelOrder(t *testing.T) {
	t.Run("cancel middle bid", func(t *testing.T) {
		book := setupTestBook(t)
		if err := book.CancelOrder("B3", "u3"); err != nil {
			t.Fatal(err)
		}
		checkIDs(t, "BUY", book.bids, "B1", "B2")
		checkIDs(t, "SELL", book.asks, "S1", "S2", "S3")
	})

	t.Run("cancel best ask", func(t *testing.T) {
		book := setupTestBook(t)
		if err := book.CancelOrder("S3", "u6"); err != nil {
			t.Fatal(err)
		}
		checkIDs(t, "BUY", book.bids, "B1", "B3", "B2")
		checkIDs(t, "SELL", book.asks, "S1", "S2")
		if best := book.BestAsk(); best == nil || best.ID != "S2" {
			t.Fatalf("expected S2 after cancellation, got %+v", best)
		}
	})
}

func TestUnauthorizedCancel(t *testing.T) {
	book := setupTestBook(t)
	if err := book.CancelOrder("B1", "u2"); err == nil {
		t.Fatal("u2 should not be able to cancel u1's order")
	}
	checkIDs(t, "BUY", book.bids, "B1", "B3", "B2")
	checkIDs(t, "SELL", book.asks, "S1", "S2", "S3")
}

func TestCancelUnknownOrder(t *testing.T) {
	book := setupTestBook(t)
	if err := book.CancelOrder("missing", "u1"); err == nil {
		t.Fatal("expected an error for an unknown order")
	}
	checkIDs(t, "BUY", book.bids, "B1", "B3", "B2")
	checkIDs(t, "SELL", book.asks, "S1", "S2", "S3")
}

func TestCancelPartiallyFilledOrder(t *testing.T) {
	book := setupTestBook(t)
	bid := book.BestBid()
	if bid == nil {
		t.Fatal("expected a bid")
	}
	if err := bid.ApplyFill(4); err != nil {
		t.Fatal(err)
	}
	if err := book.CancelOrder(bid.ID, bid.UserID); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, "BUY", book.bids, "B1", "B3")
	if bid.FilledQuantity() != 4 || bid.RemainingQty != 6 {
		t.Errorf("cancellation changed the fill history: %+v", bid)
	}
}

func TestRemoveFilledOrder(t *testing.T) {
	for _, side := range []string{"BUY", "SELL"} {
		t.Run(side, func(t *testing.T) {
			book := setupTestBook(t)
			order := book.BestBid()
			if side == "SELL" {
				order = book.BestAsk()
			}
			if order == nil {
				t.Fatal("expected a resting order")
			}
			// Fill after insertion because AddOrder rejects already-filled orders.
			if err := order.ApplyFill(order.RemainingQty); err != nil {
				t.Fatal(err)
			}
			if err := book.CancelOrder(order.ID, order.UserID); err == nil {
				t.Fatal("cancelling a fully filled order should fail")
			}
			if err := book.RemoveFilledOrder(order.ID); err != nil {
				t.Fatal(err)
			}
			if side == "BUY" {
				checkIDs(t, "BUY", book.bids, "B1", "B3")
				checkIDs(t, "SELL", book.asks, "S1", "S2", "S3")
			} else {
				checkIDs(t, "BUY", book.bids, "B1", "B3", "B2")
				checkIDs(t, "SELL", book.asks, "S1", "S2")
			}
		})
	}
}

func TestRemoveUnfilledOrder(t *testing.T) {
	book := setupTestBook(t)
	for _, id := range []string{"B1", "S1", "missing"} {
		if err := book.RemoveFilledOrder(id); err == nil {
			t.Errorf("expected removal of %s to fail", id)
		}
	}
	checkIDs(t, "BUY", book.bids, "B1", "B3", "B2")
	checkIDs(t, "SELL", book.asks, "S1", "S2", "S3")
}
