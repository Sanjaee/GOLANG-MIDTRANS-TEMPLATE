package model

import "time"

type Order struct {
	ID          string `json:"id"`
	OrderID     string `json:"order_id"`
	GrossAmount int64  `json:"gross_amount"`
	Status      string `json:"status"`
	SnapToken   string `json:"snap_token,omitempty"`
	PaymentType string `json:"payment_type,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
}

type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Price     int64  `json:"price"`
	Name      string `json:"name"`
}

// Payment relasi 1:1 dengan Order (satu order satu payment).
type Payment struct {
	ID            string     `json:"id"`
	OrderID       string     `json:"order_id"`
	TransactionID string     `json:"transaction_id,omitempty"`
	PaymentType   string     `json:"payment_type,omitempty"`
	Status        string     `json:"status"`
	Amount        int64      `json:"amount"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// OrderHistoryItem satu baris item di history (order + product name).
type OrderHistoryItem struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int    `json:"quantity"`
	Price       int64  `json:"price"`
	Subtotal    int64  `json:"subtotal"`
}

// OrderHistory satu order di history dengan items dan payment.
type OrderHistory struct {
	OrderID     string             `json:"order_id"`
	GrossAmount int64              `json:"gross_amount"`
	Status      string             `json:"status"`
	CreatedAt   string             `json:"created_at"`
	Payment     *Payment           `json:"payment,omitempty"`
	Items       []OrderHistoryItem `json:"items"`
}
