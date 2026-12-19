package main

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("item not found")

type Item struct {
	ID   int
	Name string
}

type ItemRepository interface {
	Create(name string) Item
	Get(id int) (Item, error)
	List() []Item
}

type MemoryItemRepository struct {
	mu     sync.RWMutex
	nextID int
	byID   map[int]Item
}

func NewMemoryItemRepository() *MemoryItemRepository {
	return &MemoryItemRepository{
		nextID: 1,
		byID:   make(map[int]Item),
	}
}

func (r *MemoryItemRepository) Create(name string) Item {
	r.mu.Lock()
	defer r.mu.Unlock()

	item := Item{ID: r.nextID, Name: name}
	r.nextID++
	r.byID[item.ID] = item
	return item
}

func (r *MemoryItemRepository) Get(id int) (Item, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, ok := r.byID[id]
	if !ok {
		return Item{}, ErrNotFound
	}
	return item, nil
}

func (r *MemoryItemRepository) List() []Item {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]Item, 0, len(r.byID))
	for _, item := range r.byID {
		items = append(items, item)
	}
	return items
}

func main() {
	var repository ItemRepository = NewMemoryItemRepository()
	item := repository.Create("keyboard")
	_, _ = repository.Get(item.ID)
	_ = repository.List()
}
