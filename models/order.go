package models

import (
	"time"

	"go.laravel.com/db"
)

type OrderLineItem struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Qty       int64  `json:"qty"`
	UnitPrice int64  `json:"unit_price"`
}

type Order struct {
	ID           int64                    `json:"id"`
	OrderNumber  string                   `json:"order_number"`
	CustomerName *string                  `json:"customer_name" db:",default"`
	CustomerID   *int64                   `json:"customer_id"`
	ItemSummary  string                   `json:"item_summary"`
	Status       string                   `json:"status" db:",default"`
	Amount       int64                    `json:"amount"`
	DueDate      string                   `json:"due_date" db:",default"`
	Notes        string                   `json:"notes" db:",default"`
	LineItems    db.JSON[[]OrderLineItem] `json:"line_items" db:",default"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`
}
