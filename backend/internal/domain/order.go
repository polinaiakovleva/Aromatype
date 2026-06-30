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
	PerfumeID       int
	Status          OrderStatus
	AmountCents     int
	Currency        string
	Provider        string
	ProviderRef     string
	Phone           string
	Email           string
	DeliveryAddress string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
