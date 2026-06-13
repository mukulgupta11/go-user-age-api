package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	dbsqlc "github.com/example/user-age-api/db/sqlc"
	"github.com/example/user-age-api/internal/models"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("user not found")

type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (models.User, error)
	GetByID(ctx context.Context, id int32) (models.User, error)
	List(ctx context.Context, limit, offset int32) ([]models.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (models.User, error)
	Delete(ctx context.Context, id int32) error
}

type PostgresUserRepository struct {
	queries dbsqlc.Querier
}

func NewPostgresUserRepository(queries dbsqlc.Querier) *PostgresUserRepository {
	return &PostgresUserRepository{queries: queries}
}

func (r *PostgresUserRepository) Create(
	ctx context.Context,
	name string,
	dob time.Time,
) (models.User, error) {
	user, err := r.queries.CreateUser(ctx, dbsqlc.CreateUserParams{Name: name, Dob: dob})
	if err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}
	return toModel(user), nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id int32) (models.User, error) {
	user, err := r.queries.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("get user: %w", err)
	}
	return toModel(user), nil
}

func (r *PostgresUserRepository) List(
	ctx context.Context,
	limit,
	offset int32,
) ([]models.User, error) {
	users, err := r.queries.ListUsers(ctx, dbsqlc.ListUsersParams{
		PageSize:   limit,
		PageOffset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	result := make([]models.User, 0, len(users))
	for _, user := range users {
		result = append(result, toModel(user))
	}
	return result, nil
}

func (r *PostgresUserRepository) Update(
	ctx context.Context,
	id int32,
	name string,
	dob time.Time,
) (models.User, error) {
	user, err := r.queries.UpdateUser(ctx, dbsqlc.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, fmt.Errorf("update user: %w", err)
	}
	return toModel(user), nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id int32) error {
	rowsAffected, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func toModel(user dbsqlc.User) models.User {
	return models.User{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob,
	}
}
