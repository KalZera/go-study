package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewProduct(t *testing.T) {
	product, err := NewProduct("Sample Product", 19.99)
	assert.Nil(t, err)
	assert.NotNil(t, product)
	assert.NotEmpty(t, product.ID)
	assert.Equal(t, "Sample Product", product.Name)
	assert.Equal(t, 19.99, product.Price)
}

func TestProductWhenNameIsRequired(t *testing.T) {
	product, err := NewProduct("", 19.99)
	assert.Nil(t, product)
	assert.Equal(t, ErrNameIsRequired, err)
}

func TestProductWhenPriceIsRequired(t *testing.T) {
	product, err := NewProduct("Sample Product", 0)
	assert.Nil(t, product)
	assert.Equal(t, ErrPriceIsRequired, err)
}

func TestProductWhenPriceMustBePositive(t *testing.T) {
	product, err := NewProduct("Sample Product", -10)
	assert.Nil(t, product)
	assert.Equal(t, ErrPriceMustBePositive, err)
}

func TestProductValidate(t *testing.T) {
	p, err := NewProduct("Valid Product", 29.99)
	assert.Nil(t, err)
	assert.NotNil(t, p)
	assert.Nil(t, p.Validate())
}
