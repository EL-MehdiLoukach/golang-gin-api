package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Product represents a product in the system
type Product struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name"`
	Description string             `json:"description" bson:"description"`
	SKU         string             `json:"sku" bson:"sku"`
	Price       float64            `json:"price" bson:"price"`
	Category    string             `json:"category" bson:"category"`
	Brand       string             `json:"brand" bson:"brand"`
	Stock       int                `json:"stock" bson:"stock"`
	IsActive    bool               `json:"is_active" bson:"is_active"`
	Images      []string           `json:"images" bson:"images"`
	Tags        []string           `json:"tags" bson:"tags"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

// ProductCreateRequest represents the request payload for creating a product
type ProductCreateRequest struct {
	Name        string   `json:"name" binding:"required,min=1,max=200"`
	Description string   `json:"description" binding:"required,min=1,max=1000"`
	SKU         string   `json:"sku" binding:"required,min=1,max=50"`
	Price       float64  `json:"price" binding:"required,gt=0"`
	Category    string   `json:"category" binding:"required,min=1,max=100"`
	Brand       string   `json:"brand" binding:"required,min=1,max=100"`
	Stock       int      `json:"stock" binding:"required,gte=0"`
	Images      []string `json:"images"`
	Tags        []string `json:"tags"`
}

// ProductUpdateRequest represents the request payload for updating a product
type ProductUpdateRequest struct {
	Name        string   `json:"name,omitempty" binding:"omitempty,min=1,max=200"`
	Description string   `json:"description,omitempty" binding:"omitempty,min=1,max=1000"`
	Price       *float64 `json:"price,omitempty" binding:"omitempty,gt=0"`
	Category    string   `json:"category,omitempty" binding:"omitempty,min=1,max=100"`
	Brand       string   `json:"brand,omitempty" binding:"omitempty,min=1,max=100"`
	Stock       *int     `json:"stock,omitempty" binding:"omitempty,gte=0"`
	IsActive    *bool    `json:"is_active,omitempty"`
	Images      []string `json:"images,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// ProductResponse represents the response payload for product data
type ProductResponse struct {
	ID          primitive.ObjectID `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	SKU         string             `json:"sku"`
	Price       float64            `json:"price"`
	Category    string             `json:"category"`
	Brand       string             `json:"brand"`
	Stock       int                `json:"stock"`
	IsActive    bool               `json:"is_active"`
	Images      []string           `json:"images"`
	Tags        []string           `json:"tags"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// ToResponse converts Product to ProductResponse
func (p *Product) ToResponse() *ProductResponse {
	return &ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		SKU:         p.SKU,
		Price:       p.Price,
		Category:    p.Category,
		Brand:       p.Brand,
		Stock:       p.Stock,
		IsActive:    p.IsActive,
		Images:      p.Images,
		Tags:        p.Tags,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
