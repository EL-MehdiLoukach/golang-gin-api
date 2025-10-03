package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID primitive.ObjectID `json:"product_id" bson:"product_id"`
	Name      string             `json:"name" bson:"name"`
	SKU       string             `json:"sku" bson:"sku"`
	Price     float64            `json:"price" bson:"price"`
	Quantity  int                `json:"quantity" bson:"quantity"`
	Total     float64            `json:"total" bson:"total"`
}

// Order represents an order in the system
type Order struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber  string             `json:"order_number" bson:"order_number"`
	UserID       primitive.ObjectID `json:"user_id" bson:"user_id"`
	Items        []OrderItem        `json:"items" bson:"items"`
	TotalAmount  float64            `json:"total_amount" bson:"total_amount"`
	Status       OrderStatus        `json:"status" bson:"status"`
	ShippingInfo ShippingInfo       `json:"shipping_info" bson:"shipping_info"`
	PaymentInfo  PaymentInfo        `json:"payment_info" bson:"payment_info"`
	Notes        string             `json:"notes" bson:"notes"`
	CreatedAt    time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at" bson:"updated_at"`
}

// ShippingInfo represents shipping information for an order
type ShippingInfo struct {
	Address     string `json:"address" bson:"address"`
	City        string `json:"city" bson:"city"`
	State       string `json:"state" bson:"state"`
	PostalCode  string `json:"postal_code" bson:"postal_code"`
	Country     string `json:"country" bson:"country"`
	PhoneNumber string `json:"phone_number" bson:"phone_number"`
}

// PaymentInfo represents payment information for an order
type PaymentInfo struct {
	Method          string    `json:"method" bson:"method"`
	TransactionID   string    `json:"transaction_id" bson:"transaction_id"`
	PaymentStatus   string    `json:"payment_status" bson:"payment_status"`
	PaymentDate     time.Time `json:"payment_date" bson:"payment_date"`
	Amount          float64   `json:"amount" bson:"amount"`
}

// OrderCreateRequest represents the request payload for creating an order
type OrderCreateRequest struct {
	Items        []OrderItemRequest `json:"items" binding:"required,min=1"`
	ShippingInfo ShippingInfo       `json:"shipping_info" binding:"required"`
	PaymentInfo  PaymentInfoRequest `json:"payment_info" binding:"required"`
	Notes        string             `json:"notes"`
}

// OrderItemRequest represents an item in an order creation request
type OrderItemRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,gt=0"`
}

// PaymentInfoRequest represents payment information in an order creation request
type PaymentInfoRequest struct {
	Method        string `json:"method" binding:"required,oneof=credit_card debit_card paypal bank_transfer"`
	TransactionID string `json:"transaction_id"`
}

// OrderUpdateRequest represents the request payload for updating an order
type OrderUpdateRequest struct {
	Status       *OrderStatus  `json:"status,omitempty"`
	ShippingInfo *ShippingInfo `json:"shipping_info,omitempty"`
	Notes        string        `json:"notes,omitempty"`
}

// OrderResponse represents the response payload for order data
type OrderResponse struct {
	ID           primitive.ObjectID `json:"id"`
	OrderNumber  string             `json:"order_number"`
	UserID       primitive.ObjectID `json:"user_id"`
	Items        []OrderItem        `json:"items"`
	TotalAmount  float64            `json:"total_amount"`
	Status       OrderStatus        `json:"status"`
	ShippingInfo ShippingInfo       `json:"shipping_info"`
	PaymentInfo  PaymentInfo        `json:"payment_info"`
	Notes        string             `json:"notes"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

// ToResponse converts Order to OrderResponse
func (o *Order) ToResponse() *OrderResponse {
	return &OrderResponse{
		ID:           o.ID,
		OrderNumber:  o.OrderNumber,
		UserID:       o.UserID,
		Items:        o.Items,
		TotalAmount:  o.TotalAmount,
		Status:       o.Status,
		ShippingInfo: o.ShippingInfo,
		PaymentInfo:  o.PaymentInfo,
		Notes:        o.Notes,
		CreatedAt:    o.CreatedAt,
		UpdatedAt:    o.UpdatedAt,
	}
}
