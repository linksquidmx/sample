package handlers

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/linksquidmx/ls_erp_joyce/backend/models"
	"github.com/linksquidmx/ls_erp_joyce/backend/services/createProduct/application"
	"github.com/linksquidmx/ls_erp_joyce/backend/services/createProduct/domain"
)

// Inventory handlers.

func HandleSaveProduct(ctx context.Context, userCredentials *models.AuthUser, productRepository domain.ProductRepository, payload string, imagesQty int32) (int64, error) {
	// Validar que el usuario tenga privilegios de administrador.
	if !userCredentials.FullAccess {
		return 0, errors.New("ls006")
	}

	// Instanciar Servicio
	createProductSvc := application.NewCreateProductUseCase(productRepository)

	// Deserializar el payload JSON a la estructura requestData.
	requestData := &models.Product{}
	if err := json.Unmarshal([]byte(payload), &requestData); err != nil {
		return 0, errors.New("ls002")
	}

	dto := application.CreateProductDTO{
		SupplierCode: requestData.SupplierCode,
		CategoryID:   requestData.CategoryID,
		BrandID:      requestData.BrandID,
		Name:         requestData.Name,
		Stock:        requestData.StockStore,
		MinStock:     requestData.MinStock,
		RetailPrice:  requestData.RetailPrice,
		UnitID:       requestData.UnitID,
		State:        requestData.State,
		ImagesQty:    imagesQty,
	}

	// Ejecutar el caso de uso.
	productID, err := createProductSvc.Execute(ctx, dto)
	if err != nil {
		return 0, err
	}

	// 6. Devolver el resultado
	return productID, nil
}
