package services

import (
	"context"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/adaptivelimiter"
	"github.com/tamboto2000/erajaya-technical-test/product"
)

type InventoryService struct {
	productMgr *product.ProductManager
	limiter    adaptivelimiter.AdaptiveLimiter[any]
}

func NewInventoryService(productMgr *product.ProductManager, limiter adaptivelimiter.AdaptiveLimiter[any]) *InventoryService {
	return &InventoryService{
		productMgr: productMgr,
		limiter:    limiter,
	}
}

func (svc *InventoryService) AddProduct(ctx context.Context, req CreateProductRequest) (product.Product, error) {
	var prod product.Product

	err := failsafe.With(svc.limiter).Run(func() error {
		var err error
		prod, err = svc.productMgr.Create(ctx, req.SKU, req.Name, req.QTY, req.Price)
		return err
	})

	return prod, err
}

func (svc *InventoryService) GetProductBySKU(ctx context.Context, sku string) (product.Product, error) {
	var prod product.Product

	err := failsafe.With(svc.limiter).Run(func() error {
		var err error
		prod, err = svc.productMgr.BySKU(ctx, sku)
		return err
	})

	return prod, err
}

func (svc *InventoryService) DeleteProductBySKU(ctx context.Context, sku string) error {
	err := failsafe.With(svc.limiter).Run(func() error {
		return svc.productMgr.DeleteBySKU(ctx, sku)
	})

	return err
}

func (svc *InventoryService) UpdateProductBySKU(ctx context.Context, sku string, req UpdateProductRequest) (product.Product, error) {
	var prod product.Product

	err := failsafe.With(svc.limiter).Run(func() error {
		var err error
		prod, err = svc.productMgr.UpdateBySKU(ctx, sku, req.SKU, req.Name, req.QTY, req.Price)
		return err
	})

	return prod, err
}

func (svc *InventoryService) SearchProducts(ctx context.Context, filter product.ProductPaginateFilter) ([]product.Product, error) {
	var prods []product.Product
	err := failsafe.With(svc.limiter).Run(func() error {
		var err error
		prods, err = svc.productMgr.Paginate(ctx, filter)
		return err
	})

	return prods, err
}
