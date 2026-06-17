package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/ganesh/go-user-api/internal/models"
	"github.com/ganesh/go-user-api/internal/repository"
	"go.uber.org/zap"
)

const dateLayout = "2006-01-02"

// ErrInvalidDOB is returned when the date of birth is in the future.
var ErrInvalidDOB = errors.New("date of birth cannot be in the future")

// UserService handles business logic for user operations.
type UserService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

// NewUserService creates a new UserService.
func NewUserService(repo repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

// CreateUser validates the input, creates a user, and returns the response.
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	name := strings.TrimSpace(req.Name)

	dob, err := time.Parse(dateLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	if dob.After(time.Now().UTC()) {
		return models.UserResponse{}, ErrInvalidDOB
	}

	user, err := s.repo.Create(ctx, name, dob)
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user created", zap.Int32("user_id", user.ID), zap.String("name", name))

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format(dateLayout),
	}, nil
}

// GetUserByID retrieves a user by ID and returns the response with calculated age.
func (s *UserService) GetUserByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return models.UserWithAgeResponse{}, err
		}
		s.logger.Error("failed to get user", zap.Int32("user_id", id), zap.Error(err))
		return models.UserWithAgeResponse{}, err
	}

	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format(dateLayout),
		Age:  CalculateAge(user.Dob.Time),
	}, nil
}

// ListUsers returns a paginated list of users with their ages.
func (s *UserService) ListUsers(ctx context.Context, page, limit int) ([]models.UserWithAgeResponse, int64, error) {
	// Normalize pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	users, err := s.repo.List(ctx, int32(limit), int32(offset))
	if err != nil {
		s.logger.Error("failed to list users", zap.Error(err))
		return nil, 0, err
	}

	totalCount, err := s.repo.Count(ctx)
	if err != nil {
		s.logger.Error("failed to count users", zap.Error(err))
		return nil, 0, err
	}

	result := make([]models.UserWithAgeResponse, len(users))
	for i, user := range users {
		result[i] = models.UserWithAgeResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  user.Dob.Time.Format(dateLayout),
			Age:  CalculateAge(user.Dob.Time),
		}
	}

	return result, totalCount, nil
}

// UpdateUser validates the input, updates a user, and returns the response.
func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	name := strings.TrimSpace(req.Name)

	dob, err := time.Parse(dateLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	if dob.After(time.Now().UTC()) {
		return models.UserResponse{}, ErrInvalidDOB
	}

	user, err := s.repo.Update(ctx, id, name, dob)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return models.UserResponse{}, err
		}
		s.logger.Error("failed to update user", zap.Int32("user_id", id), zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user updated", zap.Int32("user_id", user.ID), zap.String("name", name))

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format(dateLayout),
	}, nil
}

// DeleteUser removes a user by ID. Returns nil even if user didn't exist (idempotent).
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		s.logger.Error("failed to delete user", zap.Int32("user_id", id), zap.Error(err))
		return err
	}

	s.logger.Info("user deleted", zap.Int32("user_id", id))
	return nil
}

// CalculateAge computes a person's age in complete years from their date of birth.
//
// Edge cases handled:
//   - Birthday today: age has incremented (you ARE that age on your birthday)
//   - Birthday tomorrow: age has NOT incremented yet
//   - Leap year DOB (Feb 29): on non-leap years, age increments on March 1
//
// Uses UTC to avoid timezone drift on the server.
func CalculateAge(dob time.Time) int {
	now := time.Now().UTC()
	dob = dob.UTC()

	age := now.Year() - dob.Year()

	// If this year's birthday hasn't occurred yet, subtract one
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	// Guard against negative ages (shouldn't happen with validation, but be safe)
	return int(math.Max(float64(age), 0))
}
