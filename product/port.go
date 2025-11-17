package product

import (
	"ecommerce/domain"
	prdctHndler "ecommerce/rest/handlers/product"
)

type Service interface {
	prdctHndler.Service
}

type ProductRepo interface {
	Create(domain.Product) (*domain.Product, error)
	Get(productID int) (*domain.Product, error)
	List() ([]*domain.Product, error)
	Delete(productID int) error
	Update(p domain.Product) (*domain.Product, error)
}
