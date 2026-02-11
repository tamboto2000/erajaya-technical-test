package services

type ProductModelBase struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	QTY   int     `json:"qty"`
	Price float64 `json:"price"`
}

type CreateProductRequest = ProductModelBase
type UpdateProductRequest = ProductModelBase

type PurchaseRequest struct {
	QTY int `json:"qty"`
}
