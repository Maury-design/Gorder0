package adapters

import (
	"common/genproto/orderpb"
	"context"
	"stock/domain/stock"
	"sync"
)

type MemoryStockRepository struct {
	lock  *sync.RWMutex
	store map[string]*orderpb.Item
}

var stub = map[string]*orderpb.Item{
	"item_id": {
		ID:       "foo_item",
		Name:     "stub item",
		Quantity: 10000,
		PriceID:  "stub_price",
	},
	"item1": {
		ID:       "item1",
		Name:     "stub item 1",
		Quantity: 10000,
		PriceID:  "stub_item1_price",
	},
	"item2": {
		ID:       "item2",
		Name:     "stub item 2",
		Quantity: 10000,
		PriceID:  "stub_item2_price",
	},
	"item3": {
		ID:       "item3",
		Name:     "stub item 3",
		Quantity: 10000,
		PriceID:  "stub_item3_price",
	},
}

func (m MemoryStockRepository) GetItems(ctx context.Context, ids []string) ([]*orderpb.Item, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()
	var (
		res     []*orderpb.Item
		missing []string
	)
	for _, id := range ids {
		if item, exists := m.store[id]; exists {
			res = append(res, item)
		} else {
			missing = append(missing, id)
		}
	}
	if len(res) == len(ids) {
		return res, nil
	}

	return nil, &stock.NotFoundError{Missing: missing}
}

func NewMemoryStockRepository() *MemoryStockRepository {
	return &MemoryStockRepository{lock: new(sync.RWMutex), store: stub}
}
