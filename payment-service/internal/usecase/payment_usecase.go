package usecase

import (
	"errors"

	"github.com/google/uuid"
	"payment-service/internal/domain"
)

type PaymentUseCase interface {
	ProcessPayment(orderID string, amount int64) (*domain.Payment, error)
	GetPaymentByOrderID(orderID string) (*domain.Payment, error)
}

type paymentUseCase struct {
	repo domain.PaymentRepository
}

func NewPaymentUseCase(repo domain.PaymentRepository) PaymentUseCase {
	return &paymentUseCase{repo: repo}
}

func (u *paymentUseCase) ProcessPayment(orderID string, amount int64) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	payment := &domain.Payment{
		ID:            uuid.New().String(),
		OrderID:       orderID,
		Amount:        amount,
	}

	if amount > 100000 {
		payment.Status = "Declined"
		payment.TransactionID = ""
	} else {
		payment.Status = "Authorized"
		payment.TransactionID = uuid.New().String()
	}

	if err := u.repo.Save(payment); err != nil {
		return nil, err
	}

	return payment, nil
}

func (u *paymentUseCase) GetPaymentByOrderID(orderID string) (*domain.Payment, error) {
	return u.repo.GetByOrderID(orderID)
}
