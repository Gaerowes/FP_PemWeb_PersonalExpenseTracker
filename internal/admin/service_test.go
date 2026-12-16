package admin

import (
	"context"
	"errors"
	"testing"
	"time"
)

type mockRepository struct {
	updateCalled  bool
	updatedID     uint64
	updatedRole   *string
	updatedStatus *string
	updateErr     error
}

func (m *mockRepository) ListUsers(context.Context) ([]User, error) {
	return []User{}, nil
}

func (m *mockRepository) UpdateUser(
	_ context.Context,
	id uint64,
	role, status *string,
) (User, error) {
	m.updateCalled = true
	m.updatedID = id
	m.updatedRole = role
	m.updatedStatus = status

	if m.updateErr != nil {
		return User{}, m.updateErr
	}

	return User{
		ID:        id,
		FullName:  "Test User",
		Email:     "test@example.com",
		Role:      valueOr(role, "user"),
		Status:    valueOr(status, "active"),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func valueOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

func TestUpdateUserRejectsSelfModification(t *testing.T) {
	repo := &mockRepository{}
	service := NewService(repo)

	role := "user"

	_, err := service.UpdateUser(
		context.Background(),
		10,
		10,
		UpdateUserRequest{Role: &role},
	)

	if !errors.Is(err, ErrCannotModifySelf) {
		t.Fatalf("expected ErrCannotModifySelf, got %v", err)
	}

	if repo.updateCalled {
		t.Fatal("repository must not be called for self-modification")
	}
}

func TestUpdateUserRejectsInvalidRole(t *testing.T) {
	repo := &mockRepository{}
	service := NewService(repo)

	role := "superadmin"

	_, err := service.UpdateUser(
		context.Background(),
		10,
		20,
		UpdateUserRequest{Role: &role},
	)

	if !errors.Is(err, ErrInvalidUpdate) {
		t.Fatalf("expected ErrInvalidUpdate, got %v", err)
	}

	if repo.updateCalled {
		t.Fatal("repository must not be called for an invalid role")
	}
}

func TestUpdateUserAcceptsValidRole(t *testing.T) {
	repo := &mockRepository{}
	service := NewService(repo)

	role := "admin"

	user, err := service.UpdateUser(
		context.Background(),
		10,
		20,
		UpdateUserRequest{Role: &role},
	)

	if err != nil {
		t.Fatalf("expected successful update, got %v", err)
	}

	if !repo.updateCalled {
		t.Fatal("expected repository to be called")
	}

	if repo.updatedID != 20 {
		t.Fatalf("expected target ID 20, got %d", repo.updatedID)
	}

	if user.Role != "admin" {
		t.Fatalf("expected role admin, got %s", user.Role)
	}
}

func TestUpdateUserRejectsInvalidStatus(t *testing.T) {
	repo := &mockRepository{}
	service := NewService(repo)

	status := "deleted"

	_, err := service.UpdateUser(
		context.Background(),
		10,
		20,
		UpdateUserRequest{Status: &status},
	)

	if !errors.Is(err, ErrInvalidUpdate) {
		t.Fatalf("expected ErrInvalidUpdate, got %v", err)
	}

	if repo.updateCalled {
		t.Fatal("repository must not be called for an invalid status")
	}
}
