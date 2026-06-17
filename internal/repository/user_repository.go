package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ganesh/go-user-api/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ErrUserNotFound is returned when a user does not exist.
var ErrUserNotFound = errors.New("user not found")

// UserRepository defines the interface for user data access.
// The service layer depends on this interface, not the concrete implementation.
type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (sqlc.User, error)
	GetByID(ctx context.Context, id int32) (sqlc.User, error)
	List(ctx context.Context, limit, offset int32) ([]sqlc.User, error)
	Count(ctx context.Context) (int64, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (sqlc.User, error)
	Delete(ctx context.Context, id int32) error
}

// pgUserRepository is the PostgreSQL implementation of UserRepository.
type pgUserRepository struct {
	queries *sqlc.Queries
}

// NewUserRepository creates a new PostgreSQL-backed UserRepository.
func NewUserRepository(queries *sqlc.Queries) UserRepository {
	return &pgUserRepository{queries: queries}
}

func (r *pgUserRepository) Create(ctx context.Context, name string, dob time.Time) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
	})
}

func (r *pgUserRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.User{}, ErrUserNotFound
		}
		return sqlc.User{}, err
	}
	return user, nil
}

func (r *pgUserRepository) List(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *pgUserRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}

func (r *pgUserRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (sqlc.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
		ID:   id,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.User{}, ErrUserNotFound
		}
		return sqlc.User{}, err
	}
	return user, nil
}

func (r *pgUserRepository) Delete(ctx context.Context, id int32) error {
	rowsAffected, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}
