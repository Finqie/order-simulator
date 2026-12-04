package orderbook

// Эти методы сохраняют способ запуска первого учебного примера.
// Place даёт полный отчёт об исполнении как покупки, так и продажи.
type SellOrder struct {
	Seller string
	Price  int
	Amount int
}

type Trade struct {
	Seller string
	Price  int
	Amount int
}

type BuyResult struct {
	Trades    []Trade
	Remaining int
}

func (b *Book) AddSell(order SellOrder) error {
	_, err := b.Place(Sell, order.Seller, order.Amount, order.Price)
	return err
}

func (b *Book) Buy(amount, limitPrice int) (BuyResult, error) {
	receipt, err := b.Place(Buy, "Покупатель", amount, limitPrice)
	if err != nil {
		return BuyResult{}, err
	}
	result := BuyResult{Remaining: receipt.Remaining}
	for _, fill := range receipt.Fills {
		result.Trades = append(result.Trades, Trade{fill.SellerName, fill.Price, fill.Amount})
	}
	return result, nil
}

func (b *Book) SellOrders() []SellOrder {
	_, sales := b.Snapshot()
	orders := make([]SellOrder, len(sales))
	for i, sellOrder := range sales {
		orders[i] = SellOrder{sellOrder.Owner, sellOrder.Price, sellOrder.Amount}
	}
	return orders
}
