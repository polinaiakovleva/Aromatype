package usecase

import (
	"context"

	"aromatype/internal/domain"
)

type OrderService struct {
	orders  OrderRepository
	payment PaymentProvider // may be nil until provider is wired
}

func NewOrderService(orders OrderRepository, payment PaymentProvider) *OrderService {
	return &OrderService{orders: orders, payment: payment}
}

// CreateOrder inserts a pending order.
// Payment is intentionally NOT called here until a provider is wired.
func (s *OrderService) CreateOrder(ctx context.Context, telegramID int64, items []domain.OrderItemInput, currency, phone, email, deliveryAddress string) (domain.Order, error) {
	if len(items) == 0 {
		return domain.Order{}, domain.ErrEmptyOrder
	}
	for _, it := range items {
		if it.PerfumeID <= 0 || it.Quantity <= 0 || it.AmountCents <= 0 {
			return domain.Order{}, domain.ErrInvalidOrderItem
		}
	}
	return s.orders.Create(ctx, telegramID, items, currency, phone, email, deliveryAddress)
}

func (s *OrderService) GetUserOrders(ctx context.Context, telegramID int64) ([]domain.Order, error) {
	return s.orders.GetByUser(ctx, telegramID)
}

func (s *OrderService) CancelOrder(ctx context.Context, telegramID int64, orderID int) error {
	return s.orders.Cancel(ctx, orderID, telegramID)
}
