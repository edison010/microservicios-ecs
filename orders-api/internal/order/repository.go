// Consultas SQL de pedidos. Los "?" evitan inyección SQL.
package order

import (
	"database/sql" // database/sql: ejecuta las consultas SQL del CRUD
	"errors"
)

var ErrNotFound = errors.New("pedido no encontrado")

// Tabla de pedidos
const schema = `
CREATE TABLE IF NOT EXISTS orders (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    customer   TEXT    NOT NULL,
    product    TEXT    NOT NULL,
    quantity   INTEGER NOT NULL CHECK (quantity > 0),
    total      REAL    NOT NULL CHECK (total >= 0),
    status     TEXT    NOT NULL DEFAULT 'pending',
    created_at TEXT    NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT    NOT NULL DEFAULT (datetime('now'))
);`

const columns = "id, customer, product, quantity, total, status, created_at, updated_at"

type Repository struct{ db *sql.DB }

// NewRepository crea la tabla si no existe
func NewRepository(db *sql.DB) (*Repository, error) {
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Repository{db: db}, nil
}

type scanner interface{ Scan(dest ...any) error }

// scan convierte una fila de la base en un Order
func scan(s scanner) (Order, error) {
	var o Order
	err := s.Scan(&o.ID, &o.Customer, &o.Product, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

// READ (SQL SELECT): List devuelve todos los pedidos
func (r *Repository) List() ([]Order, error) {
	rows, err := r.db.Query("SELECT " + columns + " FROM orders ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := []Order{}
	for rows.Next() {
		o, err := scan(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// READ (SQL SELECT): Get busca un pedido por ID
func (r *Repository) Get(id int64) (Order, error) {
	o, err := scan(r.db.QueryRow("SELECT "+columns+" FROM orders WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

// CREATE (SQL INSERT): Create guarda un pedido nuevo
func (r *Repository) Create(in CreateInput) (Order, error) {
	res, err := r.db.Exec("INSERT INTO orders (customer, product, quantity, total) VALUES (?, ?, ?, ?)",
		in.Customer, in.Product, in.Quantity, in.Total)
	if err != nil {
		return Order{}, err
	}
	id, _ := res.LastInsertId()
	return r.Get(id)
}

// UPDATE (SQL UPDATE): UpdateStatus cambia el estado de un pedido
func (r *Repository) UpdateStatus(id int64, status string) (Order, error) {
	res, err := r.db.Exec("UPDATE orders SET status = ?, updated_at = datetime('now') WHERE id = ?", status, id)
	if err != nil {
		return Order{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Order{}, ErrNotFound
	}
	return r.Get(id)
}

// DELETE (SQL DELETE): Delete elimina un pedido
func (r *Repository) Delete(id int64) error {
	res, err := r.db.Exec("DELETE FROM orders WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
