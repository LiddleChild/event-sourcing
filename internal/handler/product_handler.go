package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application/product"
	"github.com/LiddleChild/event-soucing/internal/httputil"
	"github.com/LiddleChild/event-soucing/internal/validator"
)

type ProductHandler struct {
	productSvc product.Service
}

func NewProductHandler(productSvc product.Service) ProductHandler {
	return ProductHandler{
		productSvc: productSvc,
	}
}

func (h ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) error {
	var req ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	if err := validator.ValidateStruct(req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	product, err := h.productSvc.Create(r.Context(), product.CreateCommand{
		SKU:         req.SKU,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	})
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusCreated, toProductResponse(product))
}

func (h ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) error {
	products, err := h.productSvc.List(r.Context())
	if err != nil {
		return err
	}

	response := make([]Product, 0, len(products))
	for _, product := range products {
		response = append(response, toProductResponse(product))
	}

	return httputil.WriteResponse(w, http.StatusOK, response)
}

func (h ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) error {
	product, err := h.productSvc.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusOK, toProductResponse(product))
}

func (h ProductHandler) UpdateProductByID(w http.ResponseWriter, r *http.Request) error {
	var req ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	if err := validator.ValidateStruct(req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	err := h.productSvc.UpdateByID(r.Context(), r.PathValue("id"), product.UpdateCommand{
		SKU:         req.SKU,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	})
	if err != nil {
		return err
	}

	return httputil.WriteMessage(w, http.StatusOK, "updated")
}

func (h ProductHandler) DeleteProductByID(w http.ResponseWriter, r *http.Request) error {
	if err := h.productSvc.DeleteByID(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return httputil.WriteMessage(w, http.StatusOK, "deleted")
}
