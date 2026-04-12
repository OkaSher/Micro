package usecase

import (
	"context"
	"errors"
	"time"

	"order-service/internal/domain"
	"order-service/internal/paymentgateway"

	"github.com/google/uuid"
)

type OrderUseCase interface {
	CreateOrder(ctx context.Context, customerID string, itemName string, amount int64) (*domain.Order, error)
	GetOrder(id string) (*domain.Order, error)
	ListOrdersByAmountRange(minAmount int64, maxAmount int64) ([]domain.Order, error) //novoe
	CancelOrder(id string) error
}

type orderUseCase struct {
	repo           domain.OrderRepository
	paymentGateway paymentgateway.PaymentGateway
}

var ErrPaymentServiceUnavailable = errors.New("payment service unavailable")

func NewOrderUseCase(repo domain.OrderRepository, paymentGateway paymentgateway.PaymentGateway) OrderUseCase {
	return &orderUseCase{
		repo:           repo,
		paymentGateway: paymentGateway,
	}
}

func (u *orderUseCase) CreateOrder(ctx context.Context, customerID string, itemName string, amount int64) (*domain.Order, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	order := &domain.Order{
		ID:         uuid.New().String(),
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     "Pending",
		CreatedAt:  time.Now(),
	}

	if err := u.repo.Save(order); err != nil {
		return nil, err
	}
	paymentStatus, err := u.paymentGateway.ProcessPayment(ctx, order.ID, order.Amount)
	if err != nil {
		u.repo.UpdateStatus(order.ID, "Failed")
		order.Status = "Failed"
		return order, ErrPaymentServiceUnavailable
	}

	if paymentStatus == "Authorized" {
		order.Status = "Paid"
	} else {
		order.Status = "Failed"
	}

	if err := u.repo.UpdateStatus(order.ID, order.Status); err != nil {
		return nil, err
	}

	return order, nil
}

func (u *orderUseCase) GetOrder(id string) (*domain.Order, error) {
	return u.repo.GetByID(id)
}
//novoe
func (u *orderUseCase) ListOrdersByAmountRange(minAmount int64, maxAmount int64) ([]domain.Order, error) {
	return u.repo.ListByAmountRange(minAmount, maxAmount)
}

func (u *orderUseCase) CancelOrder(id string) error {
	order, err := u.repo.GetByID(id)
	if err != nil {
		return err
	}

	if order.Status == "Paid" {
		return errors.New("cannot cancel a paid order")
	}

	if order.Status != "Pending" {
		return errors.New("only pending orders can be cancelled")
	}

	err = u.repo.UpdateStatus(id, "Cancelled")
	if err != nil {
		return err
	}

	return nil
}
