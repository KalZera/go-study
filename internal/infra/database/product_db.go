package database

import (
	"goStudyProject/internal/entity"

	"gorm.io/gorm"
)

type ProductDB struct {
	DB *gorm.DB
}

func NewProductDB(db *gorm.DB) *ProductDB {
	return &ProductDB{DB: db}
}

func (pdb *ProductDB) Create(product *entity.Product) error {
	return pdb.DB.Create(product).Error
}

func (pdb *ProductDB) FindByID(id string) (*entity.Product, error) {
	var product entity.Product
	if err := pdb.DB.Where("id = ?", id).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (pdb *ProductDB) Update(product *entity.Product) error {
	productFound, err := pdb.FindByID(product.ID.String())
	if err != nil {
		return err
	}
	return pdb.DB.Save(productFound).Error
}

func (pdb *ProductDB) Delete(id string) error {
	product, err := pdb.FindByID(id)
	if err != nil {
		return err
	}

	return pdb.DB.Delete(product).Error
}

func (pdb *ProductDB) FindAll(page, limit int, sort string) ([]*entity.Product, error) {
	var products []*entity.Product
	var err error
	if sort != "asc" && sort != "desc" && sort != "" {
		sort = "asc"
	}
	if page != 0 && limit != 0 {
		offset := (page - 1) * limit
		err = pdb.DB.Order("created_at " + sort).Limit(limit).Offset(offset).Find(&products).Error
	} else {
		err = pdb.DB.Order("created_at " + sort).Find(&products).Error

	}
	return products, err
}
