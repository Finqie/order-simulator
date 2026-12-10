package orderbook

import (
	"errors"
	"slices"
	"sync"
)

type Side uint8

const (
	Buy  Side = iota + 1 // Покупка.
	Sell                 // Продажа.
)

type RestingOrder struct {
	ID     uint64
	Owner  string
	Price  int // Копейки за акцию.
	Amount int // Остаток в целых акциях.
}

type Fill struct {
	BuyOrderID, SellOrderID uint64
	BuyerName, SellerName   string
	Price, Amount           int
}

// Receipt описывает результат в момент принятия заявки.
type Receipt struct {
	ID        uint64
	Remaining int
	Fills     []Fill
}

// Book — стакан одного инструмента. Нулевое значение готово к работе.
type Book struct {
	mu     sync.Mutex
	lastID uint64
	buys   []RestingOrder // Покупки от самой дорогой к самой дешёвой.
	sales  []RestingOrder // Продажи от самой дешёвой к самой дорогой.
}

func (b *Book) Place(side Side, owner string, amount, limitPrice int) (Receipt, error) {
	return b.place(0, side, owner, amount, limitPrice)
}

func (b *Book) PlaceWithID(id uint64, side Side, owner string, amount, limitPrice int) (Receipt, error) {
	return b.place(id, side, owner, amount, limitPrice)
}

// Place исполняет встречные заявки и ставит остаток в очередь.
func (b *Book) place(id uint64, side Side, owner string, amount, limitPrice int) (Receipt, error) {
	if side != Buy && side != Sell {
		return Receipt{}, errors.New("неизвестная сторона заявки")
	}
	if amount <= 0 || limitPrice <= 0 {
		return Receipt{}, errors.New("количество и лимитная цена должны быть положительными")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if id == 0 {
		b.lastID++
		id = b.lastID
	}

	incoming := RestingOrder{ID: id, Owner: owner, Price: limitPrice, Amount: amount}
	receipt := Receipt{ID: incoming.ID}
	var own, opposite *[]RestingOrder
	if side == Buy {
		// Для покупки ищем продавца в sales. Остаток покупки пойдёт в buys.
		own, opposite = &b.buys, &b.sales
	} else { // Продажа.
		own, opposite = &b.sales, &b.buys
	}

	for incoming.Amount > 0 && len(*opposite) > 0 {
		best := &(*opposite)[0]
		if (side == Buy && best.Price > limitPrice) || (side == Sell && best.Price < limitPrice) {
			break
		}
		// Покупателю нужно 10 акций, у продавца 4 — в сделку попадут 4.
		quantity := min(incoming.Amount, best.Amount)
		var buyer, seller *RestingOrder
		if side == Buy {
			buyer, seller = &incoming, best
		} else {
			buyer, seller = best, &incoming
		}
		fill := Fill{
			BuyOrderID:  buyer.ID,
			SellOrderID: seller.ID,
			BuyerName:   buyer.Owner,
			SellerName:  seller.Owner,
			Price:       best.Price,
			Amount:      quantity,
		}
		receipt.Fills = append(receipt.Fills, fill)
		// После этой сделки у покупателя останется 6, у продавца — 0.
		incoming.Amount -= quantity
		best.Amount -= quantity
		if best.Amount == 0 {
			clear((*opposite)[:1])
			*opposite = (*opposite)[1:]
		}
	}

	if incoming.Amount > 0 {
		// Если подходящие продажи закончились, оставшиеся 6 ждут в очереди покупок.
		*own = enqueue(*own, side, incoming)
	}
	receipt.Remaining = incoming.Amount
	return receipt, nil
}

func enqueue(queue []RestingOrder, side Side, order RestingOrder) []RestingOrder {
	for i, existing := range queue {
		// Пропускаем все заявки по равной цене: они поступили раньше.
		if (side == Buy && order.Price > existing.Price) || (side == Sell && order.Price < existing.Price) {
			return slices.Insert(queue, i, order)
		}
	}
	return append(queue, order)
}

// Cancel снимает только оставшиеся акции и сообщает их количество.
func (b *Book) Cancel(id uint64) (int, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, queue := range []*[]RestingOrder{&b.buys, &b.sales} {
		for i, order := range *queue {
			if order.ID == id {
				*queue = slices.Delete(*queue, i, i+1)
				return order.Amount, true
			}
		}
	}
	return 0, false
}

// Snapshot возвращает копии обеих сторон на один момент времени.
func (b *Book) Snapshot() (buys, sales []RestingOrder) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]RestingOrder{}, b.buys...), append([]RestingOrder{}, b.sales...)
}

func (b *Book) IsOpen(id uint64) bool {
	buys, sells := b.Snapshot()
	for _, order := range buys {
		if order.ID == id {
			return true
		}
	}
	for _, order := range sells {
		if order.ID == id {
			return true
		}
	}
	return false
}
