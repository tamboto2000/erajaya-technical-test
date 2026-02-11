package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

type Server struct {
	httpSrv *http.Server
}

func NewServer(port string, inventoryHlr *InventoryHandler, storeFrontHlr *StoreFrontHandlers) *Server {
	router := echo.New()

	Routes(router, inventoryHlr, storeFrontHlr)

	httpSrv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: router,
	}

	return &Server{
		httpSrv: httpSrv,
	}
}

func (srv *Server) Run() error {
	return srv.httpSrv.ListenAndServe()
}

func (srv *Server) Shutdown(ctx context.Context) error {
	var errs []error
	if err := srv.httpSrv.Shutdown(ctx); err != nil {
		errs = append(errs, err)
	}

	if len(errs) != 0 {
		err := errors.Join(errs...)
		return err
	}

	return nil
}
