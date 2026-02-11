package httpserver

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/tamboto2000/erajaya-technical-test/cmd/services"
	"github.com/tamboto2000/erajaya-technical-test/common"
	"github.com/tamboto2000/erajaya-technical-test/product"
	"go.uber.org/zap"
)

type InventoryHandler struct {
	inventorySvc *services.InventoryService
}

func NewInventoryHandler(inventorySvc *services.InventoryService) *InventoryHandler {
	return &InventoryHandler{inventorySvc: inventorySvc}
}

func (h *InventoryHandler) AddProduct(ectx *echo.Context) error {
	var req services.CreateProductRequest
	if err := ectx.Bind(&req); err != nil {
		return FailedToBindResponse(ectx, err)
	}

	prod, err := h.inventorySvc.AddProduct(ectx.Request().Context(), req)
	if err != nil {
		var alreadyExists common.AlreadyExistsError
		if errors.As(err, &alreadyExists) {
			return AlreadyExistsResponse(ectx, err.Error())
		}

		var validationErr common.ValidationError
		if errors.As(err, &validationErr) {
			return ValidationFailedResponse(ectx, validationErr)
		}

		return InternalServerErrorResponse(ectx)
	}

	return SuccessResponse(ectx, prod)
}

func (h *InventoryHandler) GetProductBySKU(ectx *echo.Context) error {
	sku := ectx.Param("sku")
	prod, err := h.inventorySvc.GetProductBySKU(ectx.Request().Context(), sku)
	if err != nil {
		var notFoundErr common.NotFoundError
		if errors.As(err, &notFoundErr) {
			return NotFoundResponse(ectx, notFoundErr.Message)
		}

		return InternalServerErrorResponse(ectx)
	}

	return SuccessResponse(ectx, prod)
}

func (h *InventoryHandler) DeleteProductBySKU(ectx *echo.Context) error {
	sku := ectx.Param("sku")
	err := h.inventorySvc.DeleteProductBySKU(ectx.Request().Context(), sku)
	if err != nil {
		zap.L().Error(err.Error())
		return InternalServerErrorResponse(ectx)
	}

	return SuccessResponse(ectx, nil)
}

func (h *InventoryHandler) UpdateProductBySKU(ectx *echo.Context) error {
	sku := ectx.Param("sku")
	var req services.UpdateProductRequest
	if err := ectx.Bind(&req); err != nil {
		return FailedToBindResponse(ectx, err)
	}

	prod, err := h.inventorySvc.UpdateProductBySKU(ectx.Request().Context(), sku, req)
	if err != nil {
		var validationErr common.ValidationError
		if errors.As(err, &validationErr) {
			return ValidationFailedResponse(ectx, validationErr)
		}

		var notFoundErr common.NotFoundError
		if errors.As(err, &notFoundErr) {
			return NotFoundResponse(ectx, notFoundErr.Message)
		}

		return InternalServerErrorResponse(ectx)
	}

	return SuccessResponse(ectx, prod)
}

func (h *InventoryHandler) SearchProducts(ectx *echo.Context) error {
	var param product.ProductPaginateFilter
	if err := ectx.Bind(&param); err != nil {
		return FailedToBindResponse(ectx, err)
	}

	products, err := h.inventorySvc.SearchProducts(ectx.Request().Context(), param)
	if err != nil {
		var notFoundErr common.NotFoundError
		if errors.Is(err, notFoundErr) {
			return NotFoundResponse(ectx, notFoundErr.Error())
		}

		zap.L().Error(err.Error())
		return InternalServerErrorResponse(ectx)
	}

	return SuccessResponse(ectx, products)
}
