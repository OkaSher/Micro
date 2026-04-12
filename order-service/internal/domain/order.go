package domain

import "time"

type Order struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	ItemName   string    `json:"item_name"`
	Amount     int64     `json:"amount"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type OrderRepository interface {
	Save(order *Order) error
	UpdateStatus(id string, status string) error
	GetByID(id string) (*Order, error)
	ListByAmountRange(minAmount int64, maxAmount int64) ([]Order, error) // novoe
}
