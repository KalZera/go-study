package entity

import (
	"errors"
	"goStudyProject/pkg/entity"
	"time"
)

var (
	ErrIdIsRequired        = errors.New("ID is required")
	ErrIdIsValid           = errors.New("ID is not valid")
	ErrNameIsRequired      = errors.New("Name is required")
	ErrPriceIsRequired     = errors.New("Price is required")
	ErrPriceMustBePositive = errors.New("Price must be a positive integer")
)

type Product struct {
	ID        entity.ID `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

func NewProduct(name string, price float64) (*Product, error) {
	product := &Product{
		ID:        entity.NewID(),
		Name:      name,
		Price:     price,
		CreatedAt: time.Now(),
	}

	err := product.Validate()
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (p *Product) Validate() error {
	if p.ID.String() == "" {
		return ErrIdIsRequired
	}
	if _, err := entity.ParseID(p.ID.String()); err != nil {
		return ErrIdIsValid
	}
	if p.Name == "" {
		return ErrNameIsRequired
	}
	if p.Price == 0 {
		return ErrPriceIsRequired
	}
	if p.Price < 0 {
		return ErrPriceMustBePositive
	}
	return nil
}
