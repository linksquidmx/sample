package application

import (
	"context"
	"errors"

	"github.com/linksquidmx/ls_erp_joyce/backend/services/createProduct/domain"
)

// CreateProductDTO es el DTO para el nuevo producto.
type CreateProductDTO struct {
	SupplierCode string
	CategoryID   int32
	BrandID      int32
	Name         string
	Stock        int32
	MinStock     int32
	RetailPrice  int64
	UnitID       int32
	State        int32
	ImagesQty    int32
}

// CreateProductUseService es el servicio para el caso de uso.
type CreateProductService struct {
	productRepository domain.ProductRepository
}

// NewCreateProductUseCase es el constructor para el servicio e inyecta las dependencias. Recibe un domain.ProductRepository. Devuelve una instancia de CreateProductService.
func NewCreateProductUseCase(productRepository domain.ProductRepository) *CreateProductService {
	return &CreateProductService{
		productRepository: productRepository,
	}
}

// Execute es el método principal del caso de uso. Recibe un context y una instancia de CreateProductDTO. Devuelve una instancia de domain.Product o un error.
func (s *CreateProductService) Execute(ctx context.Context, dto CreateProductDTO) (int64, error) {
	// Validar reglas de negocio.
	supplierCodeExists, err := s.productRepository.CheckIfExistsBySupplierCode(ctx, dto.SupplierCode)
	if err != nil {
		return 0, err
	}
	if supplierCodeExists {
		return 0, errors.New("ls027") // Código de error del frontend para: Ya existe un producto con el mismo nombre.
	}
	nameExists, err := s.productRepository.CheckIfExistsByName(ctx, dto.Name)
	if err != nil {
		return 0, err
	}
	if nameExists {
		return 0, errors.New("ls028") // Código de error del frontend para: Ya existe un producto con el mismo código de proveedor.
	}

	// Crear el producto
	product, err := domain.NewProduct(
		dto.SupplierCode,
		dto.Name,
		dto.CategoryID,
		dto.BrandID,
		dto.Stock,
		dto.MinStock,
		dto.UnitID,
		dto.State,
		dto.RetailPrice,
	)
	if err != nil {
		return 0, err
	}

	// Agregar las imágenes al producto.
	err = product.AddImages(dto.ImagesQty)
	if err != nil {
		return 0, err
	}

	// Guardar el producto.
	productID, err := s.productRepository.SaveProduct(ctx, product)
	if err != nil {
		return 0, err
	}

	return productID, nil
}
