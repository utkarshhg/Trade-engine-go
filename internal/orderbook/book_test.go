package orderbook

import (
	"testing"

	"github.com/utkarshhg/trade-engine-go/internal/domain"
)

func TestAddBuyOrder(t *testing.T) {
	book := NewOrderBook()

	order := domain.Order{
		ID:           "B1",
		Side:         "BUY",
		Symbol:       "ABC",
		Price:        100,
		Quantity:     10,
		RemainingQty: 10,
	}

	err := book.AddOrder(&order)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(book.bids) != 1 {
		t.Errorf("expected 1 bid, got %d", len(book.bids))
	}

	if len(book.asks) != 0 {
		t.Errorf("expected 0 asks, got %d", len(book.asks))
	}
}

func TestAddNilOrder(t *testing.T) {
	// Arrange
	book := NewOrderBook()

	// Act
	err := book.AddOrder(nil)

	// Assert
	if err == nil {
		t.Fatal("expected an error for a nil order")
	}

	if len(book.bids) != 0 || len(book.asks) != 0 {
		t.Errorf("expected an empty book, got %d bids and %d asks",
			len(book.bids), len(book.asks))
	}
}
func TestBestBid(t * testing.T){
	book:=NewOrderBook()

	order1 := domain.Order{
		ID:           "B1",
		Side:         "BUY",
		Symbol:       "ABC",
		Price:        100,
		Quantity:     10,
		RemainingQty: 10,
		Sequence: 1,
	}
if err := book.AddOrder(&order1); err != nil {
    t.Fatalf("could not add B1: %v", err)
}


	order2 := domain.Order{
		ID:           "B3",
		Side:         "BUY",
		Symbol:       "ABC",
		Price:        105,
		Quantity:     10,
		RemainingQty: 10,
		Sequence: 3,
	}
	if err := book.AddOrder(&order2); err != nil {
    t.Fatalf("could not add B3: %v", err)
}

	order3 := domain.Order{
		ID:           "B2",
		Side:         "BUY",
		Symbol:       "ABC",
		Price:        105,
		Quantity:     10,
		RemainingQty: 10,
		Sequence: 2,
	}
		if err := book.AddOrder(&order3); err != nil {
    t.Fatalf("could not add B2: %v", err)
}

	best := book.BestBid()
	if best==nil{
		t.Fatalf("expected a best bid,got nil")
	}
	if best == nil {
    t.Fatal("expected a best bid, got nil")
}

if best.ID != "B2" {
    t.Errorf("expected best bid B2, got %s", best.ID)
}




	





}


func TestBestAsk(t *testing.T) {
	book := NewOrderBook()

	order1 := domain.Order{
		ID:           "S1",
		Side:         "SELL",
		Symbol:       "ABC",
		Price:        110,
		Quantity:     10,
		RemainingQty: 10,
		Sequence:     1,
	}

	order2 := domain.Order{
		ID:           "S2",
		Side:         "SELL",
		Symbol:       "ABC",
		Price:        105,
		Quantity:     10,
		RemainingQty: 10,
		Sequence:     3,
	}

	order3 := domain.Order{
		ID:           "S3",
		Side:         "SELL",
		Symbol:       "ABC",
		Price:        105,
		Quantity:     10,
		RemainingQty: 10,
		Sequence:     2,
	}

	if err := book.AddOrder(&order1); err != nil {
		t.Fatalf("could not add S1: %v", err)
	}

	if err := book.AddOrder(&order2); err != nil {
		t.Fatalf("could not add S2: %v", err)
	}

	if err := book.AddOrder(&order3); err != nil {
		t.Fatalf("could not add S3: %v", err)
	}

	best := book.BestAsk()

	if best == nil {
		t.Fatal("expected a best ask, got nil")
	}

	if best.ID != "S3" {
		t.Errorf("expected best ask S3, got %s", best.ID)
	}
}

func TestBestBidEmptyBook(t *testing.T) {
   book := NewOrderBook()
   best:=book.BestBid()
	if(best!=nil){
		t.Fatal("expected a best ask, got nil")
	}

   


    // Call BestBid()

    // Expect nil
}