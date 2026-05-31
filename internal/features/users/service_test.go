package users

import (
	"context"
	"testing"
)

type fakeRepository struct {
	created User
}

func (f *fakeRepository) Create(ctx context.Context, user User) (User, error) {
	user.ID = "user_123"
	f.created = user
	return user, nil
}
func (f *fakeRepository) GetByID(ctx context.Context, id string) (User, error) {
	return User{ID: id}, nil
}
func (f *fakeRepository) List(ctx context.Context) ([]User, error)            { return []User{f.created}, nil }
func (f *fakeRepository) Update(ctx context.Context, user User) (User, error) { return user, nil }
func (f *fakeRepository) Delete(ctx context.Context, id string) error         { return nil }

func TestServiceCreateDelegatesToRepository(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)

	user, err := service.Create(context.Background(), CreateUserRequest{Email: "ada@example.com", Name: "Ada"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if user.ID != "user_123" || repo.created.Email != "ada@example.com" || repo.created.Name != "Ada" {
		t.Fatalf("unexpected user: %#v", user)
	}
}
