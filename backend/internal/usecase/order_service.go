package usecase

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"aromatype/internal/domain"
)

type OrderService struct {
	orders        OrderRepository
	payment       PaymentProvider
	returnURLBase string
}

func NewOrderService(orders OrderRepository, payment PaymentProvider, returnURLBase string) *OrderService {
	return &OrderService{orders: orders, payment: payment, returnURLBase: returnURLBase}
}

// CreateOrder inserts a pending order with line items.
// Payment is a separate step (Pay) triggered explicitly by the client.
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

func (s *OrderService) Pay(ctx context.Context, telegramID int64, orderID int) (string, error) {
	order, err := s.orders.GetByIDForUser(ctx, orderID, telegramID)
	if err != nil {
		return "", err
	}
	if order.Status != domain.OrderStatusPending {
		return "", domain.ErrOrderNotPending
	}

	description := fmt.Sprintf("Заказ №%d", order.ID)
	// ?mode=shop: the browser lands back on this URL via a hard navigation —
	// either the provider's own redirect (YooKassa) or the mock page's
	// confirmation_url — never a client-side SPA transition. The frontend's
	// TMA-vs-shop router picks its branch from the URL on every fresh load,
	// and inside Telegram window.Telegram.WebApp.initData is always truthy
	// regardless of path, so a landing URL with no explicit marker gets
	// misrouted to the TMA survey tree, which has no /orders route.
	returnURL := s.returnURLBase + "/orders?mode=shop"
	metadata := map[string]string{"order_id": strconv.Itoa(order.ID)}

	confirmationURL, providerRef, err := s.payment.CreatePayment(ctx, int64(order.AmountCents), order.Currency, description, returnURL, metadata)
	if err != nil {
		return "", err
	}

	if err := s.orders.AttachPayment(ctx, order.ID, "yookassa", providerRef); err != nil {
		return "", err
	}
	return confirmationURL, nil
}

func (s *OrderService) ConfirmPayment(ctx context.Context, providerRef string) error {
	status, _, err := s.payment.GetPayment(ctx, providerRef)
	if err != nil {
		return err
	}

	order, err := s.orders.GetByProviderRef(ctx, providerRef)
	if err != nil {
		if errors.Is(err, domain.ErrOrderNotFound) {
			return nil
		}
		return err
	}

	var newStatus domain.OrderStatus
	switch status {
	case "succeeded":
		newStatus = domain.OrderStatusPaid
	case "canceled":
		newStatus = domain.OrderStatusFailed
	default:
		return nil
	}

	return s.orders.UpdateStatus(ctx, order.ID, newStatus, providerRef)
}
