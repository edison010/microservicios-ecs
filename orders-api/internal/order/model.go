package order

import (
	"errors"
	"strings"
)

// Order es un pedido guardado en orders.db.
type Order struct {
	ID        int64   `json:"id"`
	Customer  string  `json:"customer"`
	Product   string  `json:"product"`
	Quantity  int     `json:"quantity"`
	Total     float64 `json:"total"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// CreateInput son los datos para crear un pedido (POST /orders).
type CreateInput struct {
	Customer string  `json:"customer"`
	Product  string  `json:"product"`
	Quantity int     `json:"quantity"`
	Total    float64 `json:"total"`
}

// StatusInput es el nuevo estado (PATCH /orders/{id}/status).
type StatusInput struct {
	Status string `json:"status"`
}

// Estados permitidos
var validStatuses = map[string]bool{
	"pending": true, "paid": true, "shipped": true, "delivered": true, "cancelled": true,
}

// Validate revisa que los datos del pedido sean correctos
func (in *CreateInput) Validate() error {
	in.Customer, in.Product = strings.TrimSpace(in.Customer), strings.TrimSpace(in.Product)
	switch {
	case in.Customer == "":
		return errors.New("customer es obligatorio")
	case in.Product == "":
		return errors.New("product es obligatorio")
	case in.Quantity <= 0:
		return errors.New("quantity debe ser mayor que 0")
	case in.Total < 0:
		return errors.New("total no puede ser negativo")
	}
	return nil
}

// Validate revisa que el estado sea uno de los permitidos
func (in StatusInput) Validate() error {
	if !validStatuses[in.Status] {
		return errors.New("status debe ser: pending, paid, shipped, delivered o cancelled")
	}
	return nil
}
