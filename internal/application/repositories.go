package application

import (
	"fmt"
	"time"

	"piki-pomodoro/internal/domain"
)

// AppStateRepository defines the interface for app state persistence
type AppStateRepository interface {
	Save(state *domain.AppState) error
	FindByKey(key string) (*domain.AppState, error)
	Update(state *domain.AppState) error
	Delete(key string) error
	FindAll() ([]*domain.AppState, error)
	FindSystemStates() ([]*domain.AppState, error)
	FindUserStates() ([]*domain.AppState, error)
}

// Dummy implementations for missing repositories (temporary)

// DummyCycleRepository is a temporary implementation
type DummyCycleRepository struct{}

func (r *DummyCycleRepository) Save(cycle *domain.Cycle) error {
	return nil
}

func (r *DummyCycleRepository) FindByID(id string) (*domain.Cycle, error) {
	return nil, fmt.Errorf("cycle not found")
}

func (r *DummyCycleRepository) FindActiveOrCurrentCycle() (*domain.Cycle, error) {
	return nil, nil
}

func (r *DummyCycleRepository) FindByStatus(status domain.CycleStatus) ([]*domain.Cycle, error) {
	return []*domain.Cycle{}, nil
}

func (r *DummyCycleRepository) Update(cycle *domain.Cycle) error {
	return nil
}

func (r *DummyCycleRepository) Delete(id string) error {
	return nil
}

func (r *DummyCycleRepository) FindByDateRange(start, end time.Time) ([]*domain.Cycle, error) {
	return []*domain.Cycle{}, nil
}

func (r *DummyCycleRepository) FindAll() ([]*domain.Cycle, error) {
	return []*domain.Cycle{}, nil
}

// DummyStatisticsRepository is a temporary implementation
type DummyStatisticsRepository struct{}

func (r *DummyStatisticsRepository) Save(stats *domain.Statistics) error {
	return nil
}

func (r *DummyStatisticsRepository) FindByDateAndPeriod(date time.Time, period domain.StatisticsPeriod) (*domain.Statistics, error) {
	return nil, fmt.Errorf("statistics not found")
}

func (r *DummyStatisticsRepository) Update(stats *domain.Statistics) error {
	return nil
}

func (r *DummyStatisticsRepository) Delete(id string) error {
	return nil
}

func (r *DummyStatisticsRepository) FindByPeriod(period domain.StatisticsPeriod) ([]*domain.Statistics, error) {
	return []*domain.Statistics{}, nil
}

func (r *DummyStatisticsRepository) FindByDateRange(start, end time.Time, period domain.StatisticsPeriod) ([]*domain.Statistics, error) {
	return []*domain.Statistics{}, nil
}