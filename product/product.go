package product

import (
	"context"
	"errors"
	"time"

	"github.com/cohesivestack/valgo"
	"github.com/google/uuid"
	"github.com/tamboto2000/erajaya-technical-test/common"
)

type Product struct {
	ID        uuid.UUID `json:"id" db:"id"`
	SKU       string    `json:"sku" db:"sku"`
	Name      string    `json:"name" db:"name"`
	QTY       int       `json:"qty" db:"qty"`
	Price     float64   `json:"price" db:"price"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type ProductPaginateFilter struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	SKU      string `query:"sku"`
	Name     string `query:"name"`
	Order    string `query:"order"`
}

var ErrorStockIsEmpty = errors.New("stock is empty")
var ErrorInvalidQTY = errors.New("quantity must be greater than 0")
var ErrorQTYLargerThanStock = errors.New("stock can not keep up with requested quantity")

func NewProduct(sku string, name string, qty int, price float64) (Product, error) {
	validate := valgo.Is(
		valgo.String(sku, "sku").Not().Empty().MaxLength(100),
		valgo.String(name, "name").Not().Empty().MaxLength(100),
		valgo.Int(qty, "qty").GreaterThan(-1),
		valgo.Float64(price, "price").GreaterThan(0),
	)

	if !validate.Valid() {
		errMap := validate.Errors()
		var errFields []common.ValidationErrorField
		for _, e := range errMap {
			errFields = append(errFields, common.ValidationErrorField{
				Field:    e.Name(),
				Messages: e.Messages(),
			})
		}

		return Product{}, common.NewValidationError("", errFields)
	}

	uid, err := uuid.NewV7()
	if err != nil {
		return Product{}, err
	}

	product := Product{
		ID:        uid,
		SKU:       sku,
		Name:      name,
		QTY:       qty,
		Price:     price,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return product, nil
}

type ProductRepository interface {
	Save(ctx context.Context, product Product) error
	BySKU(ctx context.Context, sku string) (Product, error)
	DeleteBySKU(ctx context.Context, sku string) error
	UpdateBySKU(ctx context.Context, sku string, product Product) error
	ReduceStockBySKU(ctx context.Context, sku string, reduceBy int) error
	Paginate(ctx context.Context, filter ProductPaginateFilter) ([]Product, error)
}

type ProductManager struct {
	productRepo ProductRepository
}

func NewProductManager(productRepo ProductRepository) *ProductManager {
	return &ProductManager{productRepo: productRepo}
}

func (prodMgr *ProductManager) Create(ctx context.Context, sku, name string, qty int, price float64) (Product, error) {
	product, err := NewProduct(sku, name, qty, price)
	if err != nil {
		return Product{}, err
	}

	err = prodMgr.productRepo.Save(ctx, product)
	if err != nil {
		return Product{}, err
	}

	return product, nil
}

func (prodMgr *ProductManager) BySKU(ctx context.Context, sku string) (Product, error) {
	return prodMgr.productRepo.BySKU(ctx, sku)
}

func (prodMgr *ProductManager) DeleteBySKU(ctx context.Context, sku string) error {
	return prodMgr.productRepo.DeleteBySKU(ctx, sku)
}

func (proMgr *ProductManager) UpdateBySKU(ctx context.Context, sku, newSku, name string, qty int, price float64) (Product, error) {
	product, err := NewProduct(newSku, name, qty, price)
	if err != nil {
		return Product{}, err
	}

	_, err = proMgr.BySKU(ctx, sku)
	if err != nil {
		return Product{}, err
	}

	proMgr.productRepo.UpdateBySKU(ctx, sku, product)

	return product, nil
}

func (prodMgr *ProductManager) ReduceStockBySKU(ctx context.Context, sku string, reduceBy int) error {
	if reduceBy <= 0 {
		return ErrorInvalidQTY
	}

	product, err := prodMgr.BySKU(ctx, sku)
	if err != nil {
		return err
	}

	if product.QTY == 0 {
		return ErrorStockIsEmpty
	}

	if reduceBy > product.QTY {
		return ErrorQTYLargerThanStock
	}

	return prodMgr.productRepo.ReduceStockBySKU(ctx, sku, reduceBy)
}

func (prodMgr *ProductManager) Paginate(ctx context.Context, filter ProductPaginateFilter) ([]Product, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}

	if filter.PageSize <= 0 {
		filter.PageSize = 10
	}

	return prodMgr.productRepo.Paginate(ctx, filter)
}
