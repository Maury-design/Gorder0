package factory

import "sync"

type Supplier func(string) any

type Singleton struct {
	supplier Supplier
	locker   *sync.Mutex
	cache    map[string]any
}

func NewSingleton(supplier Supplier) *Singleton {
	return &Singleton{supplier: supplier, cache: make(map[string]any), locker: &sync.Mutex{}}
}

func (s *Singleton) Get(key string) any {
	if v, hit := s.cache[key]; hit {
		return v
	}
	s.locker.Lock()
	defer s.locker.Unlock()
	if v, hit := s.cache[key]; hit {
		return v
	}
	s.cache[key] = s.supplier(key)
	return s.cache[key]
}
