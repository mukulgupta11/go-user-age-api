package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/example/user-age-api/internal/models"
	"github.com/example/user-age-api/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidName  = errors.New("name must contain between 2 and 100 non-whitespace characters")
	ErrInvalidDOB   = errors.New("dob must be a valid date that is not in the future")
)

type UserService struct {
	repository repository.UserRepository
	logger     *zap.Logger
	now        func() time.Time
}

func NewUserService(repository repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repository: repository,
		logger:     logger,
		now:        time.Now,
	}
}

func (s *UserService) Create(
	ctx context.Context,
	name,
	dobValue string,
) (models.User, error) {
	name, dob, err := s.validateInput(name, dobValue)
	if err != nil {
		return models.User{}, err
	}

	user, err := s.repository.Create(ctx, name, dob)
	if err != nil {
		return models.User{}, err
	}
	s.logger.Info("user created", zap.Int32("user_id", user.ID))
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id int32) (models.UserWithAge, error) {
	user, err := s.repository.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return models.UserWithAge{}, ErrUserNotFound
	}
	if err != nil {
		return models.UserWithAge{}, err
	}

	return models.UserWithAge{
		User: user,
		Age:  CalculateAge(user.DOB, s.now()),
	}, nil
}

func (s *UserService) List(
	ctx context.Context,
	limit,
	offset int32,
) ([]models.UserWithAge, error) {
	users, err := s.repository.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	now := s.now()
	result := make([]models.UserWithAge, 0, len(users))
	for _, user := range users {
		result = append(result, models.UserWithAge{
			User: user,
			Age:  CalculateAge(user.DOB, now),
		})
	}
	return result, nil
}

func (s *UserService) Update(
	ctx context.Context,
	id int32,
	name,
	dobValue string,
) (models.User, error) {
	name, dob, err := s.validateInput(name, dobValue)
	if err != nil {
		return models.User{}, err
	}

	user, err := s.repository.Update(ctx, id, name, dob)
	if errors.Is(err, repository.ErrNotFound) {
		return models.User{}, ErrUserNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	s.logger.Info("user updated", zap.Int32("user_id", user.ID))
	return user, nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	err := s.repository.Delete(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	s.logger.Info("user deleted", zap.Int32("user_id", id))
	return nil
}

func (s *UserService) validateInput(name, dobValue string) (string, time.Time, error) {
	name = strings.TrimSpace(name)
	nameLength := len([]rune(name))
	if nameLength < 2 || nameLength > 100 {
		return "", time.Time{}, ErrInvalidName
	}

	dob, err := time.Parse(models.DateLayout, dobValue)
	if err != nil {
		return "", time.Time{}, ErrInvalidDOB
	}

	now := s.now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if dob.After(today) {
		return "", time.Time{}, ErrInvalidDOB
	}

	return name, dob, nil
}

func CalculateAge(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}
