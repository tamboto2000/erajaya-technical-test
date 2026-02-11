package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/adaptivelimiter"
	"github.com/go-redsync/redsync/v4"
	"github.com/tamboto2000/erajaya-technical-test/common"
	"github.com/tamboto2000/erajaya-technical-test/product"
	"go.uber.org/zap"
)

func purchaseLockKey(sku string) string {
	return fmt.Sprintf("purchase_%s", sku)
}

type StoreFrontService struct {
	productMgr *product.ProductManager
	limiter    adaptivelimiter.AdaptiveLimiter[any]
	mutex      *redsync.Redsync
}

func NewStoreFrontService(productMgr *product.ProductManager, limiter adaptivelimiter.AdaptiveLimiter[any], mutex *redsync.Redsync) *StoreFrontService {
	return &StoreFrontService{
		productMgr: productMgr,
		limiter:    limiter,
		mutex:      mutex,
	}
}

func (svc *StoreFrontService) Purchase(ctx context.Context, sku string, qty int) error {
	err := failsafe.With(svc.limiter).Run(func() error {
		mx := svc.mutex.NewMutex(purchaseLockKey(sku))
		err := mx.LockContext(ctx)
		if err != nil {
			zap.L().Error(fmt.Sprintf("failed to acquire lock: %v", err))
			if errors.Is(err, redsync.ErrFailed) {
				return common.NewOverloadError("Currently too many people purchasing the same product at the same time, please try again later")
			}

			return err
		}

		defer func() {
			_, err = mx.ExtendContext(ctx)
			if err != nil {
				zap.L().Error(fmt.Sprintf("failed to extend purchase lock: %v", err))
			}

			_, err := mx.UnlockContext(ctx)
			if err != nil {
				zap.L().Error(fmt.Sprintf("failed to unlock purchase lock: %v", err))
			}
		}()

		err = svc.productMgr.ReduceStockBySKU(ctx, sku, qty)
		if err != nil {
			return err
		}

		return nil
	})

	return err
}
