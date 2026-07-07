package domain

import "errors"

var (
	ErrPerfumeNotFound = errors.New("perfume not found")

	ErrInvalidGender = errors.New("invalid gender")

	ErrIncompleteSurvey = errors.New("survey is incomplete")

	ErrNotInCart = errors.New("perfume not in cart")

	ErrNotInFavorites = errors.New("perfume not in favorites")

	ErrUnauthorized = errors.New("unauthorized")

	ErrOrderNotFound = errors.New("order not found")

	ErrEmptyOrder = errors.New("order has no items")

	ErrInvalidOrderItem = errors.New("invalid order item")

	ErrOrderNotPending = errors.New("order is not pending")
)
