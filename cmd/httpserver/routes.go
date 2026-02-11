package httpserver

import "github.com/labstack/echo/v5"

func Routes(router *echo.Echo, inventoryHlr *InventoryHandler) {
	router.POST("/products", inventoryHlr.AddProduct)
	router.GET("/products/:sku", inventoryHlr.GetProductBySKU)
	router.PUT("/products/:sku", inventoryHlr.UpdateProductBySKU)
	router.DELETE("/products/:sku", inventoryHlr.DeleteProductBySKU)
}
