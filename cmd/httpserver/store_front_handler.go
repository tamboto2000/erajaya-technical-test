package httpserver

import (
	"errors"

	"github.com/labstack/echo/v5"
	"github.com/tamboto2000/erajaya-technical-test/cmd/services"
	"github.com/tamboto2000/erajaya-technical-test/common"
	"github.com/tamboto2000/erajaya-technical-test/product"
	"go.uber.org/zap"
)

type StoreFrontHandlers struct {
	storeFrontSvc *services.StoreFrontService
}

func NewStoreFrontHandler(storeFrontSvc *services.StoreFrontService) *StoreFrontHandlers {
	return &StoreFrontHandlers{storeFrontSvc: storeFrontSvc}
}

func (h *StoreFrontHandlers) Purchase(ectx *echo.Context) error {
	sku := ectx.Param("sku")
	var req services.PurchaseRequest
	if err := ectx.Bind(&req); err != nil {
		return FailedToBindResponse(ectx, err)
	}

	err := h.storeFrontSvc.Purchase(ectx.Request().Context(), sku, req.QTY)
	if err != nil {
		var overloadErr common.OverloadError
		if errors.As(err, &overloadErr) {
			return ServiceUnavailableResponse(ectx, err.Error())
		}

		var notFoundErr common.NotFoundError
		if errors.As(err, &notFoundErr) {
			return NotFoundResponse(ectx, err.Error())
		}

		if errors.Is(err, product.ErrorStockIsEmpty) {
			return UnprocessableResponse(ectx, err.Error())
		}

		if errors.Is(err, product.ErrorQTYLargerThanStock) {
			return UnprocessableResponse(ectx, err.Error())
		}

		if errors.Is(err, product.ErrorInvalidQTY) {
			return BadRequestResponse(ectx, err.Error())
		}

		zap.L().Error(err.Error())
		return InternalServerErrorResponse(ectx)
	}

	return SuccessResponse(ectx, nil)
}
