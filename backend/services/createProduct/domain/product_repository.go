package domain

import "context"

type ProductRepository interface {
	// SaveProduct guarda el producto. Recibe un context y una referencia a Product. Devuelve un error.
	SaveProduct(ctx context.Context, product *Product) (int64, error)

	// CheckIfExistsNySupplierCode valida si ya existe un producto con el mismo código del proveedor. Recibe un contexto y un código de proveedor. Devuelve true/false o un error.
	CheckIfExistsBySupplierCode(ctx context.Context, supplierCode string) (bool, error)

	// CheckIfExistsByName valida si ya existe un producto con el mismo nombre. Recibe un context y un nombre de producto. Devuelve true/false o un error.
	CheckIfExistsByName(ctx context.Context, name string) (bool, error)
}
