package users

import "context"

// Service owns use-case/business rules. Handlers should validate transport
// concerns and delegate application behavior here.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateUserRequest) (User, error) {
	return s.repo.Create(ctx, User{Email: req.Email, Name: req.Name})
}

func (s *Service) Get(ctx context.Context, id string) (User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateUserRequest) (User, error) {
	return s.repo.Update(ctx, User{ID: id, Email: req.Email, Name: req.Name})
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
