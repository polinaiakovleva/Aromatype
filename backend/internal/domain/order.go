package domain

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusFailed    OrderStatus = "failed"
	OrderStatusRefunded  OrderStatus = "refunded"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID              int
	UserID          int
	Status          OrderStatus
	AmountCents     int
	Currency        string
	Provider        string
	ProviderRef     string
	Phone           string
	Email           string
	DeliveryAddress string
	Items           []OrderItem
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type OrderItem struct {
	ID           int
	OrderID      int
	PerfumeID    int
	PerfumeName  string
	PerfumeBrand string
	Quantity     int
	AmountCents  int
}

type OrderItemInput struct {
	PerfumeID   int
	Quantity    int
	AmountCents int
}
