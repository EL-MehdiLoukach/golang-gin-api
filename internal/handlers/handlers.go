package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/auth"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/services"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Handlers contains all the handler dependencies
type Handlers struct {
	config         *config.Config
	userService    *services.UserService
	productService *services.ProductService
	orderService   *services.OrderService
	weatherService *services.WeatherService
	authService    *auth.AuthService
}

// NewHandlers creates a new handlers instance
func NewHandlers(
	cfg *config.Config,
	userService *services.UserService,
	productService *services.ProductService,
	orderService *services.OrderService,
	weatherService *services.WeatherService,
	authService *auth.AuthService,
) *Handlers {
	return &Handlers{
		config:         cfg,
		userService:    userService,
		productService: productService,
		orderService:   orderService,
		weatherService: weatherService,
		authService:    authService,
	}
}

// Health handles health check requests
func (h *Handlers) Health(c *gin.Context) {
	response := &models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Services: map[string]string{
			"database": "connected",
			"weather":  "available",
		},
		Uptime: "running",
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Service is healthy", response))
}

// Register handles user registration
func (h *Handlers) Register(c *gin.Context) {
	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := h.authService.Register(ctx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"REGISTRATION_FAILED",
			"Failed to register user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("User registered successfully", response))
}

// Login handles user login
func (h *Handlers) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := h.authService.Login(ctx, &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"LOGIN_FAILED",
			"Failed to login",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Login successful", response))
}

// RefreshToken handles token refresh
func (h *Handlers) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	response, err := h.authService.RefreshToken(ctx, &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"TOKEN_REFRESH_FAILED",
			"Failed to refresh token",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Token refreshed successfully", response))
}

// GetProfile handles getting user profile
func (h *Handlers) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByID(ctx, userID.(primitive.ObjectID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Profile retrieved successfully", user.ToResponse()))
}

// UpdateProfile handles updating user profile
func (h *Handlers) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	var req models.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.UpdateUser(ctx, userID.(primitive.ObjectID), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"UPDATE_FAILED",
			"Failed to update profile",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Profile updated successfully", user.ToResponse()))
}

// ChangePassword handles password change
func (h *Handlers) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := h.authService.ChangePassword(ctx, userID.(primitive.ObjectID).Hex(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"PASSWORD_CHANGE_FAILED",
			"Failed to change password",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Password changed successfully", nil))
}

// GetCurrentWeather handles current weather requests
func (h *Handlers) GetCurrentWeather(c *gin.Context) {
	var req models.WeatherRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request parameters",
			err.Error(),
		))
		return
	}

	// Validate request
	if err := h.weatherService.ValidateWeatherRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid weather request",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	weather, err := h.weatherService.GetCurrentWeather(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"WEATHER_API_ERROR",
			"Failed to get weather data",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Weather data retrieved successfully", weather))
}

// GetWeatherForecast handles weather forecast requests
func (h *Handlers) GetWeatherForecast(c *gin.Context) {
	var req models.ForecastRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request parameters",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	forecast, err := h.weatherService.GetWeatherForecast(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"WEATHER_API_ERROR",
			"Failed to get forecast data",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Forecast data retrieved successfully", forecast))
}

// RegenerateAPIKey regenerates user's API key
func (h *Handlers) RegenerateAPIKey(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			"UNAUTHORIZED",
			"User not authenticated",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	apiKey, err := h.authService.RegenerateAPIKey(ctx, userID.(primitive.ObjectID).Hex())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"API_KEY_GENERATION_FAILED",
			"Failed to regenerate API key",
			err.Error(),
		))
		return
	}

	response := map[string]string{"api_key": apiKey}
	c.JSON(http.StatusOK, models.NewSuccessResponse("API key regenerated successfully", response))
}

// User Management Handlers (Admin)

// CreateUser creates a new user (admin only)
func (h *Handlers) CreateUser(c *gin.Context) {
	var req models.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.CreateUser(ctx, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"USER_CREATION_FAILED",
			"Failed to create user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("User created successfully", user.ToResponse()))
}

// ListUsers lists all users with pagination (admin only)
func (h *Handlers) ListUsers(c *gin.Context) {
	page, limit := h.getPaginationParams(c)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	users, total, err := h.userService.ListUsers(ctx, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			"USERS_FETCH_FAILED",
			"Failed to fetch users",
			err.Error(),
		))
		return
	}

	// Convert to response format
	var userResponses []*models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, user.ToResponse())
	}

	pagination := models.CalculatePagination(page, limit, total)
	c.JSON(http.StatusOK, models.NewPaginatedResponse("Users retrieved successfully", userResponses, pagination))
}

// GetUser gets a user by ID (admin only)
func (h *Handlers) GetUser(c *gin.Context) {
	userID, err := utils.ParseObjectID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_USER_ID",
			"Invalid user ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByID(ctx, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user.ToResponse()))
}

// UpdateUser updates a user (admin only)
func (h *Handlers) UpdateUser(c *gin.Context) {
	userID, err := utils.ParseObjectID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_USER_ID",
			"Invalid user ID",
			err.Error(),
		))
		return
	}

	var req models.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"VALIDATION_ERROR",
			"Invalid request data",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.UpdateUser(ctx, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"USER_UPDATE_FAILED",
			"Failed to update user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User updated successfully", user.ToResponse()))
}

// DeleteUser deletes a user (admin only)
func (h *Handlers) DeleteUser(c *gin.Context) {
	userID, err := utils.ParseObjectID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"INVALID_USER_ID",
			"Invalid user ID",
			err.Error(),
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = h.userService.DeleteUser(ctx, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"USER_DELETION_FAILED",
			"Failed to delete user",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User deleted successfully", nil))
}

// GetUserByUsername gets a user by username (admin only)
func (h *Handlers) GetUserByUsername(c *gin.Context) {
	username := c.Param("username")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByUsername(ctx, username)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user.ToResponse()))
}

// GetUserByEmail gets a user by email (admin only)
func (h *Handlers) GetUserByEmail(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"MISSING_EMAIL",
			"Email parameter is required",
			nil,
		))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := h.userService.GetUserByEmail(ctx, email)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			"USER_NOT_FOUND",
			"User not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user.ToResponse()))
}

// Helper function to get pagination parameters
func (h *Handlers) getPaginationParams(c *gin.Context) (int, int) {
	page := utils.ParseInt(c.DefaultQuery("page", "1"), 1)
	limit := utils.ParseInt(c.DefaultQuery("limit", "10"), 10)

	// Ensure minimum values
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return page, limit
}

// Helper function to get user ID from context
func (h *Handlers) getUserID(c *gin.Context) (primitive.ObjectID, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return primitive.NilObjectID, fmt.Errorf("user not authenticated")
	}

	id, ok := userID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, fmt.Errorf("invalid user ID type")
	}

	return id, nil
}
