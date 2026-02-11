package httpserver

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/tamboto2000/erajaya-technical-test/common"
)

const (
	StatusFail    = "fail"
	StatusSuccess = "success"
)

type Response struct {
	Status  string `json:"status"`
	Title   string `json:"title,omitempty"`
	Details string `json:"details,omitempty"`
	Data    any    `json:"data,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

func SuccessResponse(ectx *echo.Context, data any) error {
	resp := Response{
		Status: StatusSuccess,
		Data:   data,
	}

	return ectx.JSON(http.StatusOK, resp)
}

func FailedToBindResponse(ectx *echo.Context, err error) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Failed to parse request body",
		Details: err.Error(),
	}

	return ectx.JSON(http.StatusBadRequest, resp)
}

func BadRequestResponse(ectx *echo.Context, msg string) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Bad request",
		Details: msg,
	}

	return ectx.JSON(http.StatusBadRequest, resp)
}

func NotFoundResponse(ectx *echo.Context, msg string) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Not found",
		Details: msg,
	}

	return ectx.JSON(http.StatusNotFound, resp)
}

func AlreadyExistsResponse(ectx *echo.Context, msg string) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Already exists",
		Details: "msg",
	}

	return ectx.JSON(http.StatusConflict, resp)
}

func ValidationFailedResponse(ectx *echo.Context, ve common.ValidationError) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Validation failed",
		Details: ve.Message,
		Errors:  ve.Fields,
	}

	return ectx.JSON(http.StatusBadRequest, resp)
}

func InternalServerErrorResponse(ectx *echo.Context) error {
	resp := Response{
		Status: StatusFail,
		Title:  "Internal Server Error",
	}

	return ectx.JSON(http.StatusInternalServerError, resp)
}

func ServiceUnavailableResponse(ectx *echo.Context, msg string) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Service unavailable",
		Details: msg,
	}

	return ectx.JSON(http.StatusServiceUnavailable, resp)
}

func UnprocessableResponse(ectx *echo.Context, msg string) error {
	resp := Response{
		Status:  StatusFail,
		Title:   "Unprocessable",
		Details: msg,
	}

	return ectx.JSON(http.StatusUnprocessableEntity, resp)
}
