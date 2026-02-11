package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tamboto2000/erajaya-technical-test/common"
	"github.com/tamboto2000/erajaya-technical-test/product"
	"github.com/vinovest/sqlx"
)

type ProductRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (repo *ProductRepository) Save(ctx context.Context, prod product.Product) error {
	// Check if product with the same SKU already exists
	_, err := repo.BySKU(ctx, prod.SKU)
	if err != nil {
		var notFoundErr common.NotFoundError
		if !errors.As(err, &notFoundErr) {
			return err
		}
	}

	if err == nil {
		return common.NewAlreadyExistsError("Product already exists")
	}

	q := `INSERT INTO products (
		id,
		sku,
		name,
		qty,
		price,
		created_at,
		updated_at
	) VALUES (
		:id,
		:sku,
		:name,
		:qty,
		:price,
		:created_at,
		:updated_at
	)`

	_, err = repo.db.NamedExecContext(ctx, q, prod)
	if err != nil {
		return err
	}

	return nil
}

func (repo *ProductRepository) BySKU(ctx context.Context, sku string) (product.Product, error) {
	q := `SELECT 
		id,
		sku,
		name,
		qty,
		price,
		created_at,
		updated_at
	FROM products WHERE sku = $1 AND deleted_at IS NULL`

	var prod product.Product
	row := repo.db.QueryRowxContext(ctx, q, sku)
	err := row.StructScan(&prod)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return product.Product{}, common.NewNotFoundError("Product not found")
		}

		return product.Product{}, err
	}

	return prod, err
}

func (repo *ProductRepository) DeleteBySKU(ctx context.Context, sku string) error {
	q := `UPDATE products SET deleted_at = $1 WHERE sku = $2`
	_, err := repo.db.ExecContext(ctx, q, time.Now(), sku)

	return err
}

type updateProductModel struct {
	OldSKU string `db:"old_sku"`
	product.Product
}

func (repo *ProductRepository) UpdateBySKU(ctx context.Context, sku string, prod product.Product) error {
	q := `UPDATE products SET
		sku = :sku,
		name = :name,
		qty = :qty,
		price = :price,
		updated_at = :updated_at
	WHERE sku = :old_sku `

	_, err := repo.db.NamedExecContext(ctx, q, updateProductModel{
		OldSKU:  sku,
		Product: prod,
	})

	return err
}

func (repo *ProductRepository) ReduceStockBySKU(ctx context.Context, sku string, reduceBy int) error {
	q := `UPDATE products SET qty = qty - $1, updated_at = CURRENT_TIMESTAMP WHERE sku = $2 AND deleted_at IS NULL`
	_, err := repo.db.ExecContext(ctx, q, reduceBy, sku)

	return err
}

func (repo *ProductRepository) Paginate(ctx context.Context, filter product.ProductPaginateFilter) ([]product.Product, error) {
	q := `SELECT id, sku, name, qty, price, created_at, updated_at
        FROM products WHERE deleted_at IS NULL %s
		ORDER BY created_at %s
		LIMIT %d OFFSET %d`

	var conds []string
	var params []any
	var paramCounter int

	if filter.Name != "" {
		paramCounter++
		conds = append(conds, fmt.Sprintf(`name ILIKE '%%' || $%d || '%%'`, paramCounter))
		params = append(params, filter.Name)
	}

	if filter.SKU != "" {
		paramCounter++
		conds = append(conds, fmt.Sprintf(`sku ILIKE '%%' || $%d || '%%'`, paramCounter))
		params = append(params, filter.SKU)
	}

	condQ := strings.Join(conds, " OR ")
	var order string
	switch strings.ToLower(filter.Order) {
	case "asc":
		order = "ASC"

	case "desc":
		order = "DESC"

	default:
		order = "ASC"
	}

	q = fmt.Sprintf(q, fmt.Sprintf(" AND ( %s )", condQ), order, filter.PageSize, ((filter.Page - 1) * filter.PageSize))

	var products []product.Product
	rows, err := repo.db.QueryxContext(ctx, q, params...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var product product.Product
		if err := rows.StructScan(&product); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, common.NewNotFoundError("no products is found")
			}

			return nil, err
		}

		products = append(products, product)
	}

	return products, nil
}
