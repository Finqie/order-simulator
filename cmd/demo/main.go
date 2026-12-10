package main

import (
	"fmt"
	"log"
	"order-simulator/internal/orderbook"
)

func main() {
	fmt.Println("Покупка из готового стакана")
	var book orderbook.Book
	place(&book, orderbook.Sell, "Анна", 4, 9900)
	place(&book, orderbook.Sell, "Борис", 8, 10000)
	place(&book, orderbook.Sell, "Вера", 5, 10100)
	place(&book, orderbook.Buy, "Илья", 10, 10000)
	_, sales := book.Snapshot()
	for _, sellOrder := range sales {
		fmt.Printf("Остаток продажи — %s, %d шт. по %s\n", sellOrder.Owner, sellOrder.Amount, price(sellOrder.Price))
	}

	fmt.Println("\nПокупатели ждут новую продажу")
	var queue orderbook.Book
	place(&queue, orderbook.Sell, "Анна", 4, 9900)
	place(&queue, orderbook.Buy, "Илья", 10, 10000)
	second := place(&queue, orderbook.Buy, "Олег", 3, 10000)
	place(&queue, orderbook.Sell, "Вера", 8, 9900)
	removed, ok := queue.Cancel(second.ID)
	if !ok {
		log.Fatal("Не найдена ожидающая заявка Олега")
	}
	fmt.Printf("Олег отменил оставшуюся покупку — %d шт.\n", removed)
	buys, sales := queue.Snapshot()
	fmt.Printf("В стакане осталось заявок на покупку — %d, на продажу — %d.\n", len(buys), len(sales))
}

func place(book *orderbook.Book, side orderbook.Side, owner string, amount, limit int) orderbook.Receipt {
	action := "купить"
	if side == orderbook.Sell {
		action = "продать"
	}
	fmt.Printf("%s просит %s %d шт., лимит %s\n", owner, action, amount, price(limit))
	result, err := book.Place(side, owner, amount, limit)
	if err != nil {
		log.Fatal(err)
	}
	for _, fill := range result.Fills {
		fmt.Printf("  Сделка — покупатель %s, продавец %s, %d шт. по %s\n",
			fill.BuyerName, fill.SellerName, fill.Amount, price(fill.Price))
	}
	if result.Remaining > 0 {
		fmt.Printf("  В очередь поставлено %d шт.\n", result.Remaining)
	}
	return result
}

func price(kopecks int) string {
	return fmt.Sprintf("%d,%02d ₽", kopecks/100, kopecks%100)
}
