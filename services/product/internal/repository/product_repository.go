package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/rob/micro_two/services/product/internal/models"
)

type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	GetByID(ctx context.Context, id string) (*models.Product, error)
	List(ctx context.Context, limit, offset int) ([]*models.Product, int, error)
	UpdateStock(ctx context.Context, id string, quantity int) error
}

type postgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) ProductRepository {
	return &postgresProductRepository{db: db}
}

func (r *postgresProductRepository) Create(ctx context.Context, product *models.Product) error {
	query := `INSERT INTO products (id, name, description, price, stock) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, product.ID, product.Name, product.Description, product.Price, product.Stock)
	if err != nil {
		return fmt.Errorf("failed to create product: %w", err)
	}
	return nil
}

func (r *postgresProductRepository) GetByID(ctx context.Context, id string) (*models.Product, error) {
	query := `SELECT id, name, description, price, stock FROM products WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var product models.Product
	err := row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	return &product, nil
}

func (r *postgresProductRepository) List(ctx context.Context, limit, offset int) ([]*models.Product, int, error) {
	query := `SELECT id, name, description, price, stock FROM products LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock); err != nil {
			return nil, 0, err
		}
		products = append(products, &p)
	}

	var count int
	err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products`).Scan(&count)
	if err != nil {
		return nil, 0, err
	}

	return products, count, nil
}

func (r *postgresProductRepository) UpdateStock(ctx context.Context, id string, quantity int) error {
	// Simple update, in real world needs transaction and check for negative stock
	query := `UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1`
	res, err := r.db.ExecContext(ctx, query, quantity, id)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("insufficient stock or product not found")
	}
	return nil
}
