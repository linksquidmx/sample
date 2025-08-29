package domain

import (
	"errors"
	"time"
)

// Product es el root aggregate.
type Product struct {
	ID            int64
	SupplierCode  string
	CategoryID    int32
	BrandID       int32
	Name          string
	Stock         int32
	MinStock      int32
	RetailPrice   int64
	UnitID        int32
	State         int32
	ProductImages []ProductImage
	Created       time.Time
	Modified      time.Time
}

// ProductImage es la entidad para una imagen del producto.
type ProductImage struct {
	ID        int64
	ProductID int64
	FileName  string
}

// NewProduct construye un nuevo producto con estado válido.
func NewProduct(supplierCode, name string, categoryID, brandID, stock, minStock, unitID, state int32, retailPrice int64) (*Product, error) {
	var (
		errorEmptyName        = errors.New("product: se requiere el nombre del producto")
		errorNegativeStock    = errors.New("product: el stock no puede ser negativo")
		errorNegativeMinStock = errors.New("product: el stock minimo no puede ser negativo")
		errorInvalidMinStock  = errors.New("product: el stock minimo no puede ser mayor al stock")
	)

	if name == "" {
		return nil, errorEmptyName
	}
	if stock < 0 {
		return nil, errorNegativeStock
	}
	if minStock < 0 {
		return nil, errorNegativeMinStock
	}
	if minStock > stock {
		return nil, errorInvalidMinStock
	}

	return &Product{
		SupplierCode:  supplierCode,
		CategoryID:    categoryID,
		BrandID:       brandID,
		Name:          name,
		Stock:         stock,
		MinStock:      minStock,
		RetailPrice:   retailPrice,
		UnitID:        unitID,
		State:         state,
		ProductImages: []ProductImage{},
		Created:       time.Now(),
		Modified:      time.Now(),
	}, nil
}

// NewProductImage construye una imagen del producto. Recibe el id del producto y el nombre del archivo. Devuelve una isntancia de ProductImage.
func NewProductImage(productID int64, fileName string) *ProductImage {
	return &ProductImage{
		ProductID: productID,
		FileName:  fileName,
	}
}

// AddImages agrega las imagenes al producto. Recibe la cantidad de imagenes que se agregarán al producto. Devuelve un error.
func (p *Product) AddImages(imagesQty int32) error {
	var errorMaxImagesExceeded = errors.New("productImages: se permiten máximo 3 imagenes por producto")

	if imagesQty >= 3 {
		return errorMaxImagesExceeded
	}
	for i := 0; i < int(imagesQty); i++ {
		image := NewProductImage(p.ID, "")
		p.ProductImages = append(p.ProductImages, *image)
	}

	return nil
}
