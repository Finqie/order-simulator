package orderbook

import (
	"slices"
	"testing"
)

func placeOrder(t *testing.T, book *Book, side Side, owner string, amount, price int) Receipt {
	t.Helper()
	receipt, err := book.Place(side, owner, amount, price)
	if err != nil {
		t.Fatal(err)
	}
	return receipt
}

func TestSellIntoWaitingBuyThenCancelRemainder(t *testing.T) {
	var book Book
	first := placeOrder(t, &book, Buy, "А", 6, 10000)
	seller := placeOrder(t, &book, Sell, "Б", 8, 9900)
	want := []Fill{{BuyerName: "А", SellerName: "Б", BuyOrderID: first.ID, SellOrderID: seller.ID, Price: 10000, Amount: 6}}
	if seller.Remaining != 2 || !slices.Equal(seller.Fills, want) {
		t.Fatalf("первая сделка: %+v, ожидаем %+v и остаток 2", seller, want)
	}
	second := placeOrder(t, &book, Buy, "В", 1, 10001)
	want = []Fill{{BuyerName: "В", SellerName: "Б", BuyOrderID: second.ID, SellOrderID: seller.ID, Price: 9900, Amount: 1}}
	if second.Remaining != 0 || !slices.Equal(second.Fills, want) {
		t.Fatalf("цена оставшейся продажи: %+v, ожидаем %+v", second, want)
	}
	if qty, ok := book.Cancel(seller.ID); !ok || qty != 1 {
		t.Fatalf("отмена остатка: %d, %v", qty, ok)
	}
	for _, id := range []uint64{first.ID, second.ID, seller.ID} {
		if _, ok := book.Cancel(id); ok {
			t.Fatalf("повторная отмена исполненной или снятой заявки %d", id)
		}
	}
	buys, sales := book.Snapshot()
	if len(buys)+len(sales) != 0 {
		t.Fatalf("ожидали пустой стакан, получили %v, %v", buys, sales)
	}
}

func TestPriceAndQueueOnEachSide(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		resting, incoming     Side
		ordinary, best, limit int
	}{
		{"buys", Buy, Sell, 10000, 10100, 10000},
		{"sales", Sell, Buy, 10000, 9900, 10000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var book Book
			a := placeOrder(t, &book, tc.resting, "А", 2, tc.ordinary)
			b := placeOrder(t, &book, tc.resting, "Б", 3, tc.ordinary)
			c := placeOrder(t, &book, tc.resting, "В", 1, tc.best)
			one := placeOrder(t, &book, tc.incoming, "Г", 2, tc.limit)
			two := placeOrder(t, &book, tc.incoming, "Д", 2, tc.limit)
			owners := map[uint64]string{a.ID: "А", b.ID: "Б", c.ID: "В", one.ID: "Г", two.ID: "Д"}
			expectFill := func(maker, taker uint64, price int) Fill {
				f := Fill{BuyOrderID: maker, SellOrderID: taker, Amount: 1, Price: price}
				if tc.resting == Sell {
					f.BuyOrderID, f.SellOrderID = f.SellOrderID, f.BuyOrderID
				}
				f.BuyerName, f.SellerName = owners[f.BuyOrderID], owners[f.SellOrderID]
				return f
			}
			if !slices.Equal(one.Fills, []Fill{expectFill(c.ID, one.ID, tc.best), expectFill(a.ID, one.ID, tc.ordinary)}) ||
				!slices.Equal(two.Fills, []Fill{expectFill(a.ID, two.ID, tc.ordinary), expectFill(b.ID, two.ID, tc.ordinary)}) {
				t.Fatalf("нарушились приоритет цены или очередь: %+v, %+v", one, two)
			}
			if q, ok := book.Cancel(b.ID); !ok || q != 2 {
				t.Fatalf("у второй заявки должно остаться 2, получено %d %v", q, ok)
			}
		})
	}
}

func TestSnapshotAndInvalidOrder(t *testing.T) {
	var book Book
	buy := placeOrder(t, &book, Buy, "А", 2, 9900)
	sell := placeOrder(t, &book, Sell, "Б", 3, 10000)
	buys, sales := book.Snapshot()
	if len(buys) != 1 || len(sales) != 1 {
		t.Fatalf("исходный стакан: %v %v", buys, sales)
	}
	buys[0].Amount, sales[0].Price = 400, 1
	if _, err := book.Place(Sell, "Г", -1, 1); err == nil {
		t.Fatal("принята продажа отрицательного количества")
	}
	buys, sales = book.Snapshot()
	if !slices.Equal(buys, []RestingOrder{{ID: buy.ID, Owner: "А", Price: 9900, Amount: 2}}) ||
		!slices.Equal(sales, []RestingOrder{{ID: sell.ID, Owner: "Б", Price: 10000, Amount: 3}}) {
		t.Fatalf("изменился исходный стакан: %v %v", buys, sales)
	}
}

func TestTwoBuyersForOneShare(t *testing.T) {
	var book Book
	sell := placeOrder(t, &book, Sell, "продавец", 1, 10000)
	start := make(chan struct{})
	type reply struct {
		name    string
		receipt Receipt
		err     error
	}
	done := make(chan reply, 2)
	for _, name := range []string{"А", "Б"} {
		go func(name string) {
			<-start
			r, err := book.Place(Buy, name, 1, 10000)
			done <- reply{name, r, err}
		}(name)
	}
	close(start)
	var winnerID, waitingID uint64
	for i := 0; i < 2; i++ {
		msg := <-done
		r := msg.receipt
		if msg.err != nil {
			t.Fatal(msg.err)
		}
		switch r.Remaining {
		case 0:
			want := []Fill{{BuyerName: msg.name, SellerName: "продавец", BuyOrderID: r.ID, SellOrderID: sell.ID, Price: 10000, Amount: 1}}
			if !slices.Equal(r.Fills, want) {
				t.Fatalf("ошибочная сделка: %+v", r)
			}
			winnerID = r.ID
		case 1:
			if len(r.Fills) != 0 {
				t.Fatalf("неисполненная заявка содержит сделку: %+v", r)
			}
			waitingID = r.ID
		default:
			t.Fatalf("остаток %d", r.Remaining)
		}
	}
	buys, sales := book.Snapshot()
	if winnerID == 0 || waitingID == 0 || winnerID == waitingID || len(sales) != 0 || len(buys) != 1 || buys[0].ID != waitingID || buys[0].Amount != 1 {
		t.Fatalf("после гонки: исполнен %d, ждёт %d; стакан %v, %v", winnerID, waitingID, buys, sales)
	}
}
