package orderbook

import (
	"slices"
	"testing"
)

func seed(t *testing.T, orders ...SellOrder) *Book {
	t.Helper()
	book := &Book{}
	for _, order := range orders {
		if err := book.AddSell(order); err != nil {
			t.Fatal(err)
		}
	}
	return book
}

func TestAgreedScenario(t *testing.T) {
	// Вводим предложения в другом порядке, чтобы проверить выбор лучшей цены.
	book := seed(t, SellOrder{"Борис", 10000, 8}, SellOrder{"Анна", 9900, 4}, SellOrder{"Вера", 10100, 5})
	buyAndCheck(t, book, 10, 10000, 0, []Trade{{"Анна", 9900, 4}, {"Борис", 10000, 6}})
	want := []SellOrder{{"Борис", 10000, 2}, {"Вера", 10100, 5}}
	if !slices.Equal(book.SellOrders(), want) {
		t.Fatalf("стакан = %v, ожидаем %v", book.SellOrders(), want)
	}
}

func buyAndCheck(t *testing.T, book *Book, quantity, limit, wantRemaining int, wantTrades []Trade) {
	t.Helper()
	result, err := book.Buy(quantity, limit)
	if err != nil || result.Remaining != wantRemaining || !slices.Equal(result.Trades, wantTrades) {
		t.Fatalf("Buy(%d, %d) = %+v, %v; ожидаем остаток %d и сделки %v", quantity, limit, result, err, wantRemaining, wantTrades)
	}
}

func TestEqualPriceQueue(t *testing.T) {
	book := seed(t, SellOrder{"Анна", 10000, 2}, SellOrder{"Борис", 10000, 1}, SellOrder{"Анна", 10100, 1})
	buyAndCheck(t, book, 1, 10000, 0, []Trade{{"Анна", 10000, 1}})
	buyAndCheck(t, book, 2, 10000, 0, []Trade{{"Анна", 10000, 1}, {"Борис", 10000, 1}})
	if !slices.Equal(book.SellOrders(), []SellOrder{{"Анна", 10100, 1}}) {
		t.Fatalf("оставшаяся заявка Анны: %v", book.SellOrders())
	}
}

func TestInsufficientLiquidity(t *testing.T) {
	book := seed(t, SellOrder{"Анна", 10000, 4}, SellOrder{"Борис", 10001, 1})
	buyAndCheck(t, book, 10, 10000, 6, []Trade{{"Анна", 10000, 4}})
	buyAndCheck(t, book, 1, 10000, 1, nil)
	buyAndCheck(t, book, 1, 10001, 0, []Trade{{"Борис", 10001, 1}})
	buyAndCheck(t, book, 1, 10001, 1, nil)
	if len(book.SellOrders()) != 0 {
		t.Fatalf("стакан должен быть пуст: %v", book.SellOrders())
	}
}

func TestInvalidInputLeavesBookIntact(t *testing.T) {
	order := SellOrder{"Анна", 10000, 2}
	book := seed(t, order)
	for _, input := range []struct{ quantity, price int }{{0, 1}, {-1, 1}, {1, 0}, {1, -1}} {
		if err := book.AddSell(SellOrder{"Борис", input.price, input.quantity}); err == nil {
			t.Fatal("принята неверная продажа", input)
		}
		if _, err := book.Buy(input.quantity, input.price); err == nil {
			t.Fatal("принята неверная покупка", input)
		}
	}
	if !slices.Equal(book.SellOrders(), []SellOrder{order}) {
		t.Fatalf("изменился стакан: %v", book.SellOrders())
	}
}
