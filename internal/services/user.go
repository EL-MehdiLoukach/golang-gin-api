package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/database"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// UserService handles user-related database operations
type UserService struct {
	db     *database.Database
	config *config.Config
}

// NewUserService creates a new user service
func NewUserService(db *database.Database, cfg *config.Config) *UserService {
	return &UserService{
		db:     db,
		config: cfg,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req *models.UserCreateRequest) (*models.User, error) {
	collection := s.db.GetCollection("users")

	// Check if user already exists
	existingUser := &models.User{}
	err := collection.FindOne(ctx, bson.M{
		"$or": []bson.M{
			{"email": req.Email},
			{"username": req.Username},
		},
	}).Decode(existingUser)

	if err == nil {
		if existingUser.Email == req.Email {
			return nil, errors.New("user with this email already exists")
		}
		if existingUser.Username == req.Username {
			return nil, errors.New("user with this username already exists")
		}
	} else if err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password, s.config.Security.BcryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Generate API key
	apiKey, err := utils.GenerateAPIKey(s.config.Security.APIKeyLength)
	if err != nil {
		return nil, fmt.Errorf("failed to generate API key: %w", err)
	}

	// Create user
	user := &models.User{
		ID:           primitive.NewObjectID(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         req.Role,
		IsActive:     true,
		APIKey:       apiKey,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err = collection.InsertOne(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserByID gets a user by ID
func (s *UserService) GetUserByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	collection := s.db.GetCollection("users")

	user := &models.User{}
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByEmail gets a user by email
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	collection := s.db.GetCollection("users")

	user := &models.User{}
	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByUsername gets a user by username
func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	collection := s.db.GetCollection("users")

	user := &models.User{}
	err := collection.FindOne(ctx, bson.M{"username": username}).Decode(user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByAPIKey gets a user by API key
func (s *UserService) GetUserByAPIKey(ctx context.Context, apiKey string) (*models.User, error) {
	collection := s.db.GetCollection("users")

	user := &models.User{}
	err := collection.FindOne(ctx, bson.M{"api_key": apiKey}).Decode(user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(ctx context.Context, id primitive.ObjectID, req *models.UserUpdateRequest) (*models.User, error) {
	collection := s.db.GetCollection("users")

	// Build update document
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if req.Username != "" {
		// Check if username is already taken
		existingUser := &models.User{}
		err := collection.FindOne(ctx, bson.M{
			"username": req.Username,
			"_id":      bson.M{"$ne": id},
		}).Decode(existingUser)
		if err == nil {
			return nil, errors.New("username already taken")
		} else if err != mongo.ErrNoDocuments {
			return nil, fmt.Errorf("failed to check username: %w", err)
		}
		update["$set"].(bson.M)["username"] = req.Username
	}

	if req.Email != "" {
		// Check if email is already taken
		existingUser := &models.User{}
		err := collection.FindOne(ctx, bson.M{
			"email": req.Email,
			"_id":   bson.M{"$ne": id},
		}).Decode(existingUser)
		if err == nil {
			return nil, errors.New("email already taken")
		} else if err != mongo.ErrNoDocuments {
			return nil, fmt.Errorf("failed to check email: %w", err)
		}
		update["$set"].(bson.M)["email"] = req.Email
	}

	if req.FirstName != "" {
		update["$set"].(bson.M)["first_name"] = req.FirstName
	}

	if req.LastName != "" {
		update["$set"].(bson.M)["last_name"] = req.LastName
	}

	if req.Role != "" {
		update["$set"].(bson.M)["role"] = req.Role
	}

	if req.IsActive != nil {
		update["$set"].(bson.M)["is_active"] = *req.IsActive
	}

	// Update user
	result := collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	user := &models.User{}
	if err := result.Decode(user); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(ctx context.Context, id primitive.ObjectID, currentPassword, newPassword string) error {
	collection := s.db.GetCollection("users")

	// Get user
	user, err := s.GetUserByID(ctx, id)
	if err != nil {
		return err
	}

	// Verify current password
	if err := utils.CheckPassword(currentPassword, user.PasswordHash); err != nil {
		return errors.New("current password is incorrect")
	}

	// Validate new password
	if err := utils.ValidatePasswordStrength(newPassword); err != nil {
		return err
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(newPassword, s.config.Security.BcryptCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	_, err = collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$set": bson.M{
				"password_hash": hashedPassword,
				"updated_at":    time.Now(),
			},
		},
	)

	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// RegenerateAPIKey regenerates a user's API key
func (s *UserService) RegenerateAPIKey(ctx context.Context, id primitive.ObjectID) (string, error) {
	collection := s.db.GetCollection("users")

	// Generate new API key
	apiKey, err := utils.GenerateAPIKey(s.config.Security.APIKeyLength)
	if err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}

	// Update user
	_, err = collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$set": bson.M{
				"api_key":    apiKey,
				"updated_at": time.Now(),
			},
		},
	)

	if err != nil {
		return "", fmt.Errorf("failed to update API key: %w", err)
	}

	return apiKey, nil
}

// ListUsers lists users with pagination
func (s *UserService) ListUsers(ctx context.Context, page, limit int) ([]*models.User, int64, error) {
	collection := s.db.GetCollection("users")

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Find users
	cursor, err := collection.Find(
		ctx,
		bson.M{},
		options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"created_at": -1}),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find users: %w", err)
	}
	defer cursor.Close(ctx)

	var users []*models.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, fmt.Errorf("failed to decode users: %w", err)
	}

	return users, total, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id primitive.ObjectID) error {
	collection := s.db.GetCollection("users")

	result, err := collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result.DeletedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}
