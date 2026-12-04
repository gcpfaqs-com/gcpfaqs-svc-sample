package postgres

import (
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"gcpreplacemes-svc-replacemes/internal/domain/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPostgresRepositoryCRUD(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		log.Fatal("set POSTGRES_TEST_DSN to run the PostgreSQL integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get underlying database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close database connection: %v", err)
		}
	})
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	repository := NewPostgresReplacemeRepository(db)
	createdAt := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	updatedAt := createdAt

	replaceme, err := models.NewReplaceme(
		"PostgreSQL repository test",
		"Test content for PostgreSQL repository CRUD",
		"https://example.com/poster.jpg",
		[]string{"integration", "postgres"},
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("create test replaceme: %v", err)
	}

	saved := false
	t.Cleanup(func() {
		if saved {
			if err := db.Where("id = ?", replaceme.ID.Value()).Delete(&replacemeRecord{}).Error; err != nil {
				t.Errorf("clean up test replaceme: %v", err)
			}
		}
	})

	if err := repository.Save(replaceme); err != nil {
		t.Fatalf("save replaceme: %v", err)
	}
	saved = true

	got, err := repository.Get(&replaceme.ID)
	if err != nil {
		t.Fatalf("get saved replaceme: %v", err)
	}
	if got.ID.Value() != replaceme.ID.Value() ||
		got.Title.Value() != replaceme.Title.Value() ||
		got.Content.Value() != replaceme.Content.Value() ||
		got.Poster.Value() != replaceme.Poster.Value() ||
		!got.CreatedAt.Equal(replaceme.CreatedAt) ||
		got.UpdatedAt.IsZero() ||
		len(got.Tags.Value()) != len(replaceme.Tags.Value()) ||
		got.Tags.Value()[0] != replaceme.Tags.Value()[0] ||
		got.Tags.Value()[1] != replaceme.Tags.Value()[1] {
		t.Fatalf("loaded replaceme does not match saved value: got %+v, want %+v", got, replaceme)
	}
	savedUpdatedAt := got.UpdatedAt

	updated, err := models.NewReplaceme(
		"Updated PostgreSQL repository test",
		"Updated test content for PostgreSQL repository CRUD",
		"https://example.com/updated-poster.jpg",
		[]string{"updated", "postgres"},
		createdAt,
		createdAt.Add(time.Minute),
	)
	if err != nil {
		t.Fatalf("create updated test replaceme: %v", err)
	}
	updated.ID = replaceme.ID

	if err := repository.Update(updated); err != nil {
		t.Fatalf("update replaceme: %v", err)
	}

	got, err = repository.Get(&updated.ID)
	if err != nil {
		t.Fatalf("get updated replaceme: %v", err)
	}
	if got.Title.Value() != updated.Title.Value() ||
		got.Content.Value() != updated.Content.Value() ||
		got.Poster.Value() != updated.Poster.Value() ||
		got.Tags.Value()[0] != updated.Tags.Value()[0] ||
		!got.UpdatedAt.After(savedUpdatedAt) {
		t.Fatalf("loaded replaceme was not updated: got %+v, want %+v", got, updated)
	}

	list, err := repository.List()
	if err != nil {
		t.Fatalf("list replacemes: %v", err)
	}
	found := false
	for _, item := range list {
		if item.ID.Value() == updated.ID.Value() {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("list did not include replaceme %q", updated.ID.Value())
	}

	if err := repository.Delete(&updated.ID); err != nil {
		t.Fatalf("delete replaceme: %v", err)
	}
	saved = false

	if _, err := repository.Get(&updated.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("get deleted replaceme error = %v, want %v", err, gorm.ErrRecordNotFound)
	}
}
