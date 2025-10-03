package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/database"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ProductService handles product-related database operations
type ProductService struct {
	db     *database.Database
	config *config.Config
}

// NewProductService creates a new product service
func NewProductService(db *database.Database, cfg *config.Config) *ProductService {
	return &ProductService{
		db:     db,
		config: cfg,
	}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, req *models.ProductCreateRequest) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	// Check if SKU already exists
	existingProduct := &models.Product{}
	err := collection.FindOne(ctx, bson.M{"sku": req.SKU}).Decode(existingProduct)
	if err == nil {
		return nil, errors.New("product with this SKU already exists")
	} else if err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("failed to check existing product: %w", err)
	}

	// Create product
	product := &models.Product{
		ID:          primitive.NewObjectID(),
		Name:        req.Name,
		Description: req.Description,
		SKU:         req.SKU,
		Price:       req.Price,
		Category:    req.Category,
		Brand:       req.Brand,
		Stock:       req.Stock,
		IsActive:    true,
		Images:      req.Images,
		Tags:        req.Tags,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = collection.InsertOne(ctx, product)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

// GetProductByID gets a product by ID
func (s *ProductService) GetProductByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	product := &models.Product{}
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

// GetProductBySKU gets a product by SKU
func (s *ProductService) GetProductBySKU(ctx context.Context, sku string) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	product := &models.Product{}
	err := collection.FindOne(ctx, bson.M{"sku": sku}).Decode(product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}

// UpdateProduct updates a product
func (s *ProductService) UpdateProduct(ctx context.Context, id primitive.ObjectID, req *models.ProductUpdateRequest) (*models.Product, error) {
	collection := s.db.GetCollection("products")

	// Build update document
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if req.Name != "" {
		update["$set"].(bson.M)["name"] = req.Name
	}

	if req.Description != "" {
		update["$set"].(bson.M)["description"] = req.Description
	}

	if req.Price != nil {
		update["$set"].(bson.M)["price"] = *req.Price
	}

	if req.Category != "" {
		update["$set"].(bson.M)["category"] = req.Category
	}

	if req.Brand != "" {
		update["$set"].(bson.M)["brand"] = req.Brand
	}

	if req.Stock != nil {
		update["$set"].(bson.M)["stock"] = *req.Stock
	}

	if req.IsActive != nil {
		update["$set"].(bson.M)["is_active"] = *req.IsActive
	}

	if req.Images != nil {
		update["$set"].(bson.M)["images"] = req.Images
	}

	if req.Tags != nil {
		update["$set"].(bson.M)["tags"] = req.Tags
	}

	// Update product
	result := collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	product := &models.Product{}
	if err := result.Decode(product); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("product not found")
		}
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

// ListProducts lists products with pagination and filtering
func (s *ProductService) ListProducts(ctx context.Context, page, limit int, category, brand string, isActive *bool) ([]*models.Product, int64, error) {
	collection := s.db.GetCollection("products")

	// Build filter
	filter := bson.M{}
	if category != "" {
		filter["category"] = category
	}
	if brand != "" {
		filter["brand"] = brand
	}
	if isActive != nil {
		filter["is_active"] = *isActive
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Find products
	cursor, err := collection.Find(
		ctx,
		filter,
		options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"created_at": -1}),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// SearchProducts searches products by name or description
func (s *ProductService) SearchProducts(ctx context.Context, query string, page, limit int) ([]*models.Product, int64, error) {
	collection := s.db.GetCollection("products")

	// Build search filter
	filter := bson.M{
		"$and": []bson.M{
			{"is_active": true},
			{
				"$or": []bson.M{
					{"name": bson.M{"$regex": query, "$options": "i"}},
					{"description": bson.M{"$regex": query, "$options": "i"}},
					{"tags": bson.M{"$in": []string{query}}},
				},
			},
		},
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count products: %w", err)
	}

	// Find products
	cursor, err := collection.Find(
		ctx,
		filter,
		options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"created_at": -1}),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find products: %w", err)
	}
	defer cursor.Close(ctx)

	var products []*models.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, 0, fmt.Errorf("failed to decode products: %w", err)
	}

	return products, total, nil
}

// GetCategories gets all unique categories
func (s *ProductService) GetCategories(ctx context.Context) ([]string, error) {
	collection := s.db.GetCollection("products")

	categories, err := collection.Distinct(ctx, "category", bson.M{"is_active": true})
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	var result []string
	for _, category := range categories {
		if str, ok := category.(string); ok {
			result = append(result, str)
		}
	}

	return result, nil
}

// GetBrands gets all unique brands
func (s *ProductService) GetBrands(ctx context.Context) ([]string, error) {
	collection := s.db.GetCollection("products")

	brands, err := collection.Distinct(ctx, "brand", bson.M{"is_active": true})
	if err != nil {
		return nil, fmt.Errorf("failed to get brands: %w", err)
	}

	var result []string
	for _, brand := range brands {
		if str, ok := brand.(string); ok {
			result = append(result, str)
		}
	}

	return result, nil
}

// UpdateStock updates product stock
func (s *ProductService) UpdateStock(ctx context.Context, id primitive.ObjectID, quantity int) error {
	collection := s.db.GetCollection("products")

	_, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$inc": bson.M{"stock": quantity},
			"$set": bson.M{"updated_at": time.Now()},
		},
	)

	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	return nil
}

// DeleteProduct deletes a product
func (s *ProductService) DeleteProduct(ctx context.Context, id primitive.ObjectID) error {
	collection := s.db.GetCollection("products")

	result, err := collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	if result.DeletedCount == 0 {
		return errors.New("product not found")
	}

	return nil
}
