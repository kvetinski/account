//go:build integration

package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kvetinski/account/internal/adapters/repository"
	"github.com/kvetinski/account/internal/domain"
	"github.com/kvetinski/account/internal/testdb"
)

type integrationSuite struct {
	db   *sql.DB
	repo *repository.Repository
}

func TestIntegrationRepositorySuite(t *testing.T) {
	db := testdb.Open(t)
	s := integrationSuite{db: db, repo: repository.New(db)}

	t.Run("CreateGetUpdateDelete", s.testCreateGetUpdateDelete)
	t.Run("CreateDuplicatePhone", s.testCreateDuplicatePhone)
	t.Run("UpdateNickConflict", s.testUpdateNickConflict)
	t.Run("DeleteNotFound", s.testDeleteNotFound)
}

func (s *integrationSuite) testCreateGetUpdateDelete(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := uuid.New()
	nick, phone := testdb.Nick(), testdb.Phone()
	created, err := s.repo.Create(ctx, id, nick, phone)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	testdb.CleanupAccount(t, s.db, id.String())
	if created.ID != id {
		t.Fatalf("expected id %s, got %s", id, created.ID)
	}
	if created.DeletedAt != nil {
		t.Fatal("expected deleted_at to be nil")
	}

	got, err := s.repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if got.Nick != nick || got.Phone != phone {
		t.Fatalf("unexpected account from GetByID: %+v", got)
	}

	time.Sleep(5 * time.Millisecond)

	newNick := testdb.Nick()
	updated, err := s.repo.UpdateNick(ctx, id, newNick)
	if err != nil {
		t.Fatalf("UpdateNick failed: %v", err)
	}
	if updated.Nick != newNick {
		t.Fatalf("expected nick %s, got %s", newNick, updated.Nick)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("expected updated_at to move forward, before=%s after=%s", created.UpdatedAt, updated.UpdatedAt)
	}

	if err = s.repo.Delete(ctx, id); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = s.repo.GetByID(ctx, id)
	if !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound after delete, got %v", err)
	}
}

func (s *integrationSuite) testCreateDuplicatePhone(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	phone := testdb.Phone()
	first, err := s.repo.Create(ctx, uuid.New(), testdb.Nick(), phone)
	if err != nil {
		t.Fatalf("first Create failed: %v", err)
	}

	testdb.CleanupAccount(t, s.db, first.ID.String())
	second, err := s.repo.Create(ctx, uuid.New(), testdb.Nick(), phone)
	if err == nil {
		testdb.CleanupAccount(t, s.db, second.ID.String())
	}
	if !errors.Is(err, domain.ErrPhoneAlreadyExists) {
		t.Fatalf("expected ErrPhoneAlreadyExists, got %v", err)
	}
}

func (s *integrationSuite) testUpdateNickConflict(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	first, err := s.repo.Create(ctx, uuid.New(), testdb.Nick(), testdb.Phone())
	if err != nil {
		t.Fatalf("first Create failed: %v", err)
	}
	testdb.CleanupAccount(t, s.db, first.ID.String())
	second, err := s.repo.Create(ctx, uuid.New(), testdb.Nick(), testdb.Phone())
	if err != nil {
		t.Fatalf("second Create failed: %v", err)
	}

	testdb.CleanupAccount(t, s.db, second.ID.String())

	_, err = s.repo.UpdateNick(ctx, second.ID, first.Nick)
	if !errors.Is(err, domain.ErrNickAlreadyExists) {
		t.Fatalf("expected ErrNickAlreadyExists, got %v", err)
	}
}

func (s *integrationSuite) testDeleteNotFound(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := s.repo.Delete(ctx, uuid.New())
	if !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound, got %v", err)
	}
}
