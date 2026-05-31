package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/your-org/api-boilerplate/internal/platform/database"
)

var ErrNotFound = errors.New("user not found")

// Repository is the port used by business logic. Swap this implementation for
// another datastore in tests or future deployments without changing handlers.
type Repository interface {
	Create(ctx context.Context, user User) (User, error)
	GetByID(ctx context.Context, id string) (User, error)
	List(ctx context.Context) ([]User, error)
	Update(ctx context.Context, user User) (User, error)
	Delete(ctx context.Context, id string) error
}

func NewRepository(db *database.DB) Repository {
	return &SQLRepository{db: db.SQL}
}

type SQLRepository struct {
	db *sql.DB
}

func (r *SQLRepository) Create(ctx context.Context, user User) (User, error) {
	stmt := `INSERT INTO users (email, name) VALUES (?, ?) RETURNING id, email, name, created_at, updated_at`
	return scanUser(r.db.QueryRowContext(ctx, stmt, user.Email, user.Name))
}

func (r *SQLRepository) GetByID(ctx context.Context, id string) (User, error) {
	stmt := `SELECT id, email, name, created_at, updated_at FROM users WHERE id = ?`
	return scanUser(r.db.QueryRowContext(ctx, stmt, id))
}

func (r *SQLRepository) List(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, email, name, created_at, updated_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *SQLRepository) Update(ctx context.Context, user User) (User, error) {
	stmt := `
		UPDATE users SET email = ?, name = ?, updated_at = datetime('now')
		WHERE id = ?
		RETURNING id, email, name, created_at, updated_at`
	return scanUser(r.db.QueryRowContext(ctx, stmt, user.Email, user.Name, user.ID))
}

func (r *SQLRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted rows: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(row scanner) (User, error) {
	var user User
	if err := row.Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	return user, nil
}
