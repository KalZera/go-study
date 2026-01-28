package database

import (
	"fmt"
	"goStudyProject/internal/entity"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCreateProduct(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Errorf("failed to connect database: %v", err)
	}
	db.AutoMigrate(&entity.Product{})
	product, err := entity.NewProduct("Test Product", 9.99)
	assert.NoError(t, err)
	productDB := NewProductDB(db)

	err = productDB.Create(product)
	assert.NoError(t, err)
	assert.NotEmpty(t, product.ID)

}

func TestFindAllProducts(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Errorf("failed to connect database: %v", err)
	}
	db.AutoMigrate(&entity.Product{})
	productDB := NewProductDB(db)
	for i := 1; i < 24; i++ {
		product, err := entity.NewProduct(fmt.Sprintf("Product %d", i), float64(i)*10)
		assert.NoError(t, err)
		productDB.Create(product)
	}

	products, err := productDB.FindAll(1, 10, "asc")
	assert.NoError(t, err)
	assert.Len(t, products, 10)
	assert.Equal(t, "Product 1", products[0].Name)
	assert.Equal(t, "Product 10", products[9].Name)

	products, err = productDB.FindAll(2, 10, "asc")
	assert.NoError(t, err)
	assert.Len(t, products, 10)
	assert.Equal(t, "Product 11", products[0].Name)
	assert.Equal(t, "Product 20", products[9].Name)

	products, err = productDB.FindAll(3, 10, "asc")
	assert.NoError(t, err)
	assert.Len(t, products, 3)
	assert.Equal(t, "Product 21", products[0].Name)
	assert.Equal(t, "Product 23", products[2].Name)
}

func TestFindProductByID(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Errorf("failed to connect database: %v", err)
	}
	db.AutoMigrate(&entity.Product{})
	productDB := NewProductDB(db)
	product, err := entity.NewProduct("Test Product", 19.99)
	assert.NoError(t, err)
	productDB.Create(product)

	foundProduct, err := productDB.FindByID(product.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, product.ID, foundProduct.ID)
	assert.Equal(t, product.Name, foundProduct.Name)
}

func TestUpdateProduct(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Errorf("failed to connect database: %v", err)
	}
	db.AutoMigrate(&entity.Product{})
	productDB := NewProductDB(db)
	product, err := entity.NewProduct("Old Product", 29.99)
	assert.NoError(t, err)
	productDB.Create(product)

	product.Name = "Updated Product"
	productDB.Update(product)

	updatedProduct, err := productDB.FindByID(product.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, "Updated Product", updatedProduct.Name)
}

func TestDeleteProduct(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Errorf("failed to connect database: %v", err)
	}
	db.AutoMigrate(&entity.Product{})
	productDB := NewProductDB(db)
	product, err := entity.NewProduct("Product to Delete", 39.99)
	assert.NoError(t, err)
	productDB.Create(product)

	err = productDB.Delete(product.ID.String())
	assert.NoError(t, err)

	deletedProduct, err := productDB.FindByID(product.ID.String())
	assert.Error(t, err)
	assert.Nil(t, deletedProduct)
}
