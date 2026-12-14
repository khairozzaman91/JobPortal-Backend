
package service

import (
	"errors"
	"testing"

	"github.com/khairozzaman91/JobPortal-Backend/domain"
)

type MockJobRepository struct {
	StoreFunc func(job domain.Job) (domain.Job, error)
}

func (m *MockJobRepository) Store(job domain.Job) (domain.Job, error) {
	return m.StoreFunc(job)
}

func (m *MockJobRepository) List(page, limit int64) ([]*domain.Job, error) {
	return nil, nil
}

func (m *MockJobRepository) Count() (int64, error) {
	return 0, nil
}

func (m *MockJobRepository) CountByUserThisMonth(userID uint) (int64, error) {
	return 0, nil
}

func (m *MockJobRepository) Get(id int) (*domain.Job, error) {
	return nil, nil
}

func (m *MockJobRepository) Update(job domain.Job) (domain.Job, error) {
	return job, nil
}

func (m *MockJobRepository) Delete(id uint) error {
	return nil
}

func (m *MockJobRepository) DeleteAll() error {
	return nil
}

func TestJobService_Store_Success(t *testing.T) {
	expected := domain.Job{}

	mockRepo := &MockJobRepository{
		StoreFunc: func(job domain.Job) (domain.Job, error) {
			return expected, nil
		},
	}

	service := NewJobService(mockRepo)

	result, err := service.Store(domain.Job{})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result != expected {
		t.Errorf("expected %+v, got %+v", expected, result)
	}
}

func TestJobService_Store_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	mockRepo := &MockJobRepository{
		StoreFunc: func(job domain.Job) (domain.Job, error) {
			return domain.Job{}, expectedErr
		},
	}

	service := NewJobService(mockRepo)

	_, err := service.Store(domain.Job{})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}
