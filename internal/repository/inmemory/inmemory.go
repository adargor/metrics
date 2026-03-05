package inmemory

import (
	"github.com/adargor/metrics/internal/entity"
	"github.com/adargor/metrics/pkg/errors"
)

// TODO: Rewrite using mutex/rwmutex
type InMemoryRepository struct {
	gauges   map[string]float64
	counters map[string]int64
}

// ~1:10:50
func NewStorage() *InMemoryRepository {
	return &InMemoryRepository{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

func (s *InMemoryRepository) Update(ent entity.Metrics) error {
	switch ent.MType {
	case entity.Gauge:
		if ent.Value == nil {
			return errors.ErrValueIsNil
		}
		s.gauges[ent.ID] = *ent.Value
	case entity.Counter:
		if ent.Delta == nil {
			return errors.ErrValueIsNil
		}
		s.counters[ent.ID] += *ent.Delta
	default:
		return errors.ErrUnknownType
	}

	return nil
}

func (s *InMemoryRepository) Get(mType, name string) (entity.Metrics, bool) {
	switch mType {
	case entity.Gauge:
		val, ok := s.gauges[name]
		if !ok {
			return entity.Metrics{}, false
		}
		return entity.Metrics{ID: name, MType: entity.Gauge, Value: &val}, true
	case entity.Counter:
		val, ok := s.counters[name]
		if !ok {
			return entity.Metrics{}, false
		}
		return entity.Metrics{ID: name, MType: entity.Counter, Delta: &val}, true
	}

	return entity.Metrics{}, false
}
