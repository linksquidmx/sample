package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/linksquidmx/ls_erp_joyce/backend/services/createProduct/domain"
)

// PostgresProductRepoditory implementa la interfaz de ProductRepository para postgres.
type PostgresProductRepository struct {
	db *pgxpool.Pool
}

// NewPostgresProductRepository es el constructor para el repositorio de product. Recibe una instancia de pgxpool.Pool. Devuelve una instancia de PostgresProductRepository.
func NewPostgresProductRepository(db *pgxpool.Pool) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

// CheckIfExistsBySupplierCode realiza la consulta para validar si ya existe supplier_code. Recibe un context y un código de proveedor. Devuelve true/false o un error.
func (r *PostgresProductRepository) CheckIfExistsBySupplierCode(ctx context.Context, supplierCode string) (bool, error) {
	var supplierCodeExists bool
	query := "SELECT EXISTS(SELECT 1 FROM products WHERE supplier_code = $1)"
	err := r.db.QueryRow(ctx, query, supplierCode).Scan(&supplierCodeExists)

	return supplierCodeExists, err
}

// CheckIfExistsByName realiza la consulta para valida si ya existe el nombre del producto. Recibe un context y un nombre de producto. Devuelve trus/false o un error.
func (r *PostgresProductRepository) CheckIfExistsByName(ctx context.Context, name string) (bool, error) {
	var nameExists bool
	query := "SELECT EXISTS(SELECT 1 FROM products WHERE name = $1)"
	err := r.db.QueryRow(ctx, query, name).Scan(&nameExists)

	return nameExists, err
}

// SaveProduct guarda el registro del nuevo producto. Recibe un context, una instancia de domain.Product. Devuelve un error.
func (r *PostgresProductRepository) SaveProduct(ctx context.Context, p *domain.Product) (int64, error) {
	// Iniciar transacción en la base de datos y asegurar que se revierta si falla.
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Construcción de la consulta.
	fields := []string{
		"supplier_code", "category_id", "brand_id", "name", "stock_store", "min_stock", "retail_price", "unit_id", "state", "created", "modified",
	}
	placeholders := []string{
		"$1", "$2", "$3", "$4", "$5", "$6", "$7", "$8", "$9", "$10", "$11",
	}
	values := []any{
		p.SupplierCode, p.CategoryID, p.BrandID, p.Name, p.Stock, p.MinStock, p.RetailPrice, p.UnitID, p.State, p.Created, p.Modified,
	}
	query := fmt.Sprintf("INSERT INTO products (%s) VALUES(%s) RETURNING id", strings.Join(fields, ", "), strings.Join(placeholders, ", "))

	// Insertar registro y obtener el ID del producto.
	err = tx.QueryRow(ctx, query, values...).Scan(&p.ID)
	if err != nil {
		return 0, err // Código de error del frontend para: Error al guardar información en la base de datos.
	}

	// Guardar imagenes del producto.
	if len(p.ProductImages) > 0 {
		imageQuery := "INSERT INTO product_images (product_id, image_path) VALUES ($1, $2)"

		// Actualizar el nombre del loar achivos de imagen.
		for i := range p.ProductImages {
			fileName := fmt.Sprintf("%d_%d.webp", p.ID, i)
			p.ProductImages[i].ProductID = p.ID
			p.ProductImages[i].FileName = fileName

			_, err := tx.Exec(ctx, imageQuery, p.ID, fileName)
			if err != nil {
				return 0, err // Código de error del frontend para: Error al guardar información en la base de datos.
			}
		}
	}

	return p.ID, tx.Commit(ctx)
}
