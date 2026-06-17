package handler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/ganesh/go-user-api/internal/models"
	"github.com/ganesh/go-user-api/internal/repository"
	"github.com/ganesh/go-user-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// UserHandler handles HTTP requests for user operations.
type UserHandler struct {
	service  *service.UserService
	validate *validator.Validate
	logger   *zap.Logger
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(svc *service.UserService, validate *validator.Validate, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  svc,
		validate: validate,
		logger:   logger,
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "bad_request",
			Message: "invalid request body",
		})
	}

	// Trim whitespace from name before validation
	req.Name = strings.TrimSpace(req.Name)

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "validation_failed",
			Message: "input validation failed",
			Details: formatValidationErrors(err),
		})
	}

	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		return h.handleServiceError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "bad_request",
			Message: "invalid user ID: must be a positive integer",
		})
	}

	user, err := h.service.GetUserByID(c.Context(), id)
	if err != nil {
		return h.handleServiceError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

// ListUsers handles GET /users
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	users, _, err := h.service.ListUsers(c.Context(), page, limit)
	if err != nil {
		return h.handleServiceError(c, err)
	}

	// Return empty array instead of null when no users
	if users == nil {
		users = []models.UserWithAgeResponse{}
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "bad_request",
			Message: "invalid user ID: must be a positive integer",
		})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "bad_request",
			Message: "invalid request body",
		})
	}

	// Trim whitespace from name before validation
	req.Name = strings.TrimSpace(req.Name)

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "validation_failed",
			Message: "input validation failed",
			Details: formatValidationErrors(err),
		})
	}

	user, err := h.service.UpdateUser(c.Context(), id, req)
	if err != nil {
		return h.handleServiceError(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIError{
			Error:   "bad_request",
			Message: "invalid user ID: must be a positive integer",
		})
	}

	if err := h.service.DeleteUser(c.Context(), id); err != nil {
		return h.handleServiceError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// parseID parses a string ID to int32, returning error for non-positive or non-numeric values.
func parseID(raw string) (int32, error) {
	id, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid ID: %s", raw)
	}
	return int32(id), nil
}

// handleServiceError maps service-layer errors to appropriate HTTP responses.
func (h *UserHandler) handleServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, repository.ErrUserNotFound):
		return c.Status(fiber.StatusNotFound).JSON(models.APIError{
			Error:   "not_found",
			Message: "user not found",
		})
	case errors.Is(err, service.ErrInvalidDOB):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(models.APIError{
			Error:   "unprocessable_entity",
			Message: err.Error(),
		})
	default:
		h.logger.Error("unexpected error", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIError{
			Error:   "internal_error",
			Message: "something went wrong",
		})
	}
}

// formatValidationErrors converts validator errors into a user-friendly format.
func formatValidationErrors(err error) []models.ValidationErrorDetail {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return nil
	}

	details := make([]models.ValidationErrorDetail, len(ve))
	for i, fe := range ve {
		field := strings.ToLower(fe.Field())
		var msg string
		switch fe.Tag() {
		case "required":
			msg = fmt.Sprintf("%s is required", field)
		case "min":
			msg = fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
		case "max":
			msg = fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
		case "datetime":
			msg = fmt.Sprintf("%s must be in YYYY-MM-DD format", field)
		default:
			msg = fmt.Sprintf("%s is invalid", field)
		}
		details[i] = models.ValidationErrorDetail{
			Field:   field,
			Message: msg,
		}
	}
	return details
}
