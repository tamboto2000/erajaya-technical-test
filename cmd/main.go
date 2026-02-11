package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/failsafe-go/failsafe-go/adaptivelimiter"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	goredislib "github.com/redis/go-redis/v9"
	"github.com/tamboto2000/erajaya-technical-test/cmd/config"
	"github.com/tamboto2000/erajaya-technical-test/cmd/database"
	"github.com/tamboto2000/erajaya-technical-test/cmd/httpserver"
	"github.com/tamboto2000/erajaya-technical-test/cmd/repositories"
	"github.com/tamboto2000/erajaya-technical-test/cmd/services"
	"github.com/tamboto2000/erajaya-technical-test/product"
	"github.com/vinovest/sqlx"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction(zap.WithCaller(true))
	if err != nil {
		panic(err.Error())
	}

	zap.ReplaceGlobals(logger)

	cfg, err := config.Load()
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	db, err := database.Connect(cfg.Database.ConnStr())
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	if cfg.Migrate {
		migration, err := database.NewMigration(db, cfg.MigratePath)
		if err != nil {
			zap.L().Fatal(err.Error())
		}

		err = migration.Up(context.Background())
		if err != nil {
			zap.L().Fatal(err.Error())
		}
	}

	dbx := database.NewDBx(db)

	limiter := adaptivelimiter.NewBuilder[any]().
		WithLimits(1, 100, 20).
		WithRecentWindow(time.Second, 30*time.Second, 50).
		WithBaselineWindow(10).
		WithQueueing(2, 3).
		Build()

	redisClient, err := initRedisClient(cfg.Redis.Host, cfg.Redis.Port)
	if err != nil {
		zap.L().Fatal(err.Error())
	}

	redsyncMutex := initRedsync(redisClient)

	productRepo := repositories.NewProductRepository(dbx)
	productMgr := product.NewProductManager(productRepo)

	inventorySvc := services.NewInventoryService(productMgr, limiter)
	inventoryHlr := httpserver.NewInventoryHandler(inventorySvc)

	storeFrontSvc := services.NewStoreFrontService(productMgr, limiter, redsyncMutex)
	storeFrontHlr := httpserver.NewStoreFrontHandler(storeFrontSvc)

	server := httpserver.NewServer(cfg.HTTPPort, inventoryHlr, storeFrontHlr)
	go func() {
		if err := server.Run(); err != nil {
			zap.L().Error(err.Error())
		}
	}()

	listenForInterrupt(server, dbx, redisClient)
}

func listenForInterrupt(srv *httpserver.Server, dbx *sqlx.DB, redisClient *goredislib.Client) {
	c := make(chan os.Signal, 1) // we need to reserve to buffer size 1, so the notifier are not blocked
	signal.Notify(c, os.Interrupt, syscall.SIGTERM, syscall.SIGABRT, syscall.SIGINT)

	<-c

	ctx := context.Background()
	ctx, cancelFunc := context.WithDeadline(ctx, time.Now().Add(30*time.Second))
	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Error(err.Error())
	}

	if err := redisClient.Close(); err != nil {
		zap.L().Error(err.Error())
	}

	if err := dbx.Close(); err != nil {
		zap.L().Error(err.Error())
	}

	zap.L().Info("Server is shut down")
	if err := dbx.Close(); err != nil {
		zap.L().Error(err.Error())
	}

	close(c)
	cancelFunc()
}

func initRedisClient(host, port string) (*goredislib.Client, error) {
	redisClient := goredislib.NewClient(&goredislib.Options{
		Addr: fmt.Sprintf("%s:%s", host, port),
	})

	statusCmd := redisClient.Ping(context.Background())
	if err := statusCmd.Err(); err != nil {
		return nil, fmt.Errorf("can't connect to Redis: %v", err)
	}

	return redisClient, nil
}

func initRedsync(redisClient *goredislib.Client) *redsync.Redsync {
	redsyncPool := goredis.NewPool(redisClient)
	redsyncMutex := redsync.New(redsyncPool)

	return redsyncMutex
}
