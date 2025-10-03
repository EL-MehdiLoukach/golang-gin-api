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

// OrderService handles order-related database operations
type OrderService struct {
	db             *database.Database
	config         *config.Config
	productService *ProductService
}

// NewOrderService creates a new order service
func NewOrderService(db *database.Database, cfg *config.Config) *OrderService {
	return &OrderService{
		db:             db,
		config:         cfg,
		productService: NewProductService(db, cfg),
	}
}

// CreateOrder creates a new order
func (s *OrderService) CreateOrder(ctx context.Context, userID primitive.ObjectID, req *models.OrderCreateRequest) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	// Validate and process order items
	var orderItems []models.OrderItem
	var totalAmount float64

	for _, itemReq := range req.Items {
		productID, err := utils.ParseObjectID(itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("invalid product ID: %s", itemReq.ProductID)
		}

		// Get product details
		product, err := s.productService.GetProductByID(ctx, productID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %s", itemReq.ProductID)
		}

		// Check stock availability
		if product.Stock < itemReq.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s", product.Name)
		}

		// Calculate item total
		itemTotal := product.Price * float64(itemReq.Quantity)

		orderItem := models.OrderItem{
			ProductID: productID,
			Name:      product.Name,
			SKU:       product.SKU,
			Price:     product.Price,
			Quantity:  itemReq.Quantity,
			Total:     itemTotal,
		}

		orderItems = append(orderItems, orderItem)
		totalAmount += itemTotal
	}

	// Generate order number
	orderNumber, err := s.generateOrderNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to generate order number: %w", err)
	}

	// Create order
	order := &models.Order{
		ID:           primitive.NewObjectID(),
		OrderNumber:  orderNumber,
		UserID:       userID,
		Items:        orderItems,
		TotalAmount:  totalAmount,
		Status:       models.OrderStatusPending,
		ShippingInfo: req.ShippingInfo,
		PaymentInfo: models.PaymentInfo{
			Method:        req.PaymentInfo.Method,
			TransactionID: req.PaymentInfo.TransactionID,
			PaymentStatus: "pending",
			Amount:        totalAmount,
		},
		Notes:     req.Notes,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Start transaction to ensure data consistency
	session, err := s.db.GetCollection("orders").Database().Client().StartSession()
	if err != nil {
		return nil, fmt.Errorf("failed to start session: %w", err)
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (interface{}, error) {
		// Insert order
		_, err := collection.InsertOne(sc, order)
		if err != nil {
			return nil, fmt.Errorf("failed to create order: %w", err)
		}

		// Update product stock
		for _, item := range orderItems {
			err := s.productService.UpdateStock(sc, item.ProductID, -item.Quantity)
			if err != nil {
				return nil, fmt.Errorf("failed to update stock for product %s: %w", item.ProductID.Hex(), err)
			}
		}

		return nil, nil
	})

	if err != nil {
		return nil, err
	}

	return order, nil
}

// GetOrderByID gets an order by ID
func (s *OrderService) GetOrderByID(ctx context.Context, id primitive.ObjectID) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	order := &models.Order{}
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("order not found")
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

// GetOrderByNumber gets an order by order number
func (s *OrderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	order := &models.Order{}
	err := collection.FindOne(ctx, bson.M{"order_number": orderNumber}).Decode(order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("order not found")
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

// GetUserOrders gets orders for a specific user
func (s *OrderService) GetUserOrders(ctx context.Context, userID primitive.ObjectID, page, limit int) ([]*models.Order, int64, error) {
	collection := s.db.GetCollection("orders")

	filter := bson.M{"user_id": userID}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Find orders
	cursor, err := collection.Find(
		ctx,
		filter,
		options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"created_at": -1}),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// UpdateOrder updates an order
func (s *OrderService) UpdateOrder(ctx context.Context, id primitive.ObjectID, req *models.OrderUpdateRequest) (*models.Order, error) {
	collection := s.db.GetCollection("orders")

	// Build update document
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if req.Status != nil {
		update["$set"].(bson.M)["status"] = *req.Status
	}

	if req.ShippingInfo != nil {
		update["$set"].(bson.M)["shipping_info"] = *req.ShippingInfo
	}

	if req.Notes != "" {
		update["$set"].(bson.M)["notes"] = req.Notes
	}

	// Update order
	result := collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	order := &models.Order{}
	if err := result.Decode(order); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("order not found")
		}
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	return order, nil
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(ctx context.Context, id primitive.ObjectID) error {
	collection := s.db.GetCollection("orders")

	// Get order first to restore stock
	order, err := s.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	// Check if order can be cancelled
	if order.Status == models.OrderStatusDelivered || order.Status == models.OrderStatusCancelled {
		return errors.New("order cannot be cancelled")
	}

	// Start transaction
	session, err := collection.Database().Client().StartSession()
	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (interface{}, error) {
		// Update order status
		_, err := collection.UpdateOne(
			sc,
			bson.M{"_id": id},
			bson.M{
				"$set": bson.M{
					"status":     models.OrderStatusCancelled,
					"updated_at": time.Now(),
				},
			},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to cancel order: %w", err)
		}

		// Restore product stock
		for _, item := range order.Items {
			err := s.productService.UpdateStock(sc, item.ProductID, item.Quantity)
			if err != nil {
				return nil, fmt.Errorf("failed to restore stock for product %s: %w", item.ProductID.Hex(), err)
			}
		}

		return nil, nil
	})

	return err
}

// ListAllOrders lists all orders (admin function)
func (s *OrderService) ListAllOrders(ctx context.Context, page, limit int, status models.OrderStatus) ([]*models.Order, int64, error) {
	collection := s.db.GetCollection("orders")

	// Build filter
	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}

	// Calculate skip
	skip := (page - 1) * limit

	// Get total count
	total, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	// Find orders
	cursor, err := collection.Find(
		ctx,
		filter,
		options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"created_at": -1}),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find orders: %w", err)
	}
	defer cursor.Close(ctx)

	var orders []*models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, fmt.Errorf("failed to decode orders: %w", err)
	}

	return orders, total, nil
}

// generateOrderNumber generates a unique order number
func (s *OrderService) generateOrderNumber(ctx context.Context) (string, error) {
	collection := s.db.GetCollection("orders")

	for i := 0; i < 10; i++ { // Try up to 10 times
		// Generate order number with timestamp and random string
		timestamp := time.Now().Format("20060102")
		randomStr, err := utils.GenerateRandomString(6)
		if err != nil {
			return "", err
		}

		orderNumber := fmt.Sprintf("ORD-%s-%s", timestamp, randomStr)

		// Check if order number already exists
		count, err := collection.CountDocuments(ctx, bson.M{"order_number": orderNumber})
		if err != nil {
			return "", err
		}

		if count == 0 {
			return orderNumber, nil
		}
	}

	return "", errors.New("failed to generate unique order number")
}
