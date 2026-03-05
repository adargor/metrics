package service

import (
	"strconv"

	"github.com/adargor/metrics/internal/entity"
	"github.com/adargor/metrics/pkg/errors"
)

type MetricsRepository interface {
	Update(ent entity.Metrics) error
	// Get(mType, name string)
}

type MetricsService struct {
	metricsRepository MetricsRepository
}

func NewMetricService(metricsRepository MetricsRepository) *MetricsService {
	return &MetricsService{metricsRepository: metricsRepository}
}

func (s *MetricsService) Update(mType, name, rawValue string) error {
	ent := entity.Metrics{
		ID:    name,
		MType: mType,
	}

	switch mType {
	case entity.Gauge:
		val, err := strconv.ParseFloat(rawValue, 64)
		if err != nil {
			return errors.ErrInvalidValue
		}
		ent.Value = &val
	case entity.Counter:
		val, err := strconv.ParseInt(rawValue, 10, 64)
		if err != nil {
			return errors.ErrInvalidValue
		}
		ent.Delta = &val
	default:
		return errors.ErrUnknownType
	}

	return s.metricsRepository.Update(ent)
}
