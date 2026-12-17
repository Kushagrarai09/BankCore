package models

import "time"

type Customer struct {
	ID string `json:"id"`
	FullName string `json:"full_name"`
	Email string `json:"email"`
	Role string `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}
type Account struct {
	ID string `json:"id"`
	CustomerID string `json:"customer_id"`
	AccountNumber string `json:"account_number"`
	AccountType string `json:"account_type"`
	Currency string `json:"currency"`
	Balance string `json:"balance"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
type Transfer struct {
	ID string `json:"id"`
	FromAccount string `json:"from_account"`
	ToAccount string `json:"to_account"`
	Amount string `json:"amount"`
	Currency string `json:"currency"`
	Status string `json:"status"`
	Reference string `json:"reference"`
	Description string `json:"description"`
	CreatedAt time.Time `json:"created_at"`
}
