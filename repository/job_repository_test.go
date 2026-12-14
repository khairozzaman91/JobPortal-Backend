package repository

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/khairozzaman91/JobPortal-Backend/domain"
)

func TestJobRepository_Store_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	repo := NewJobRepository(sqlxDB)

	job := domain.Job{
		Title:           "Backend Engineer",
		Description:     "Go Developer",
		CompanyName:     "ABC Company",
		Location:        "Dhaka",
		Salary:          50000,
		JobType:         "Full-time",
		ExperienceLevel: "Junior",
		PostedBy:        1,
		IsActive:        true,
	}

	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO jobs")).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(1, now, now),
		)

	result, err := repo.Store(job)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.ID != 1 {
		t.Errorf("expected ID 1, got %d", result.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestJobRepository_Store_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	sqlxDB := sqlx.NewDb(db, "sqlmock")
	repo := NewJobRepository(sqlxDB)

	expectedErr := errors.New("database error")

	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO jobs")).
		WillReturnError(expectedErr)

	_, err = repo.Store(domain.Job{})

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
