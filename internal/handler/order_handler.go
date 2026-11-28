package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	applicationorder "github.com/LiddleChild/event-soucing/internal/application/order"
	"github.com/LiddleChild/event-soucing/internal/httputil"
	"github.com/LiddleChild/event-soucing/internal/validator"
)

type OrderHandler struct {
	orderSvc applicationorder.Service
}

func NewOrderHandler(orderSvc applicationorder.Service) OrderHandler {
	return OrderHandler{orderSvc: orderSvc}
}

func (h OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) error {
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	if err := validator.ValidateStruct(req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	items := make([]applicationorder.CreateOrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, applicationorder.CreateOrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	created, err := h.orderSvc.Create(r.Context(), applicationorder.CreateCommand{Items: items})
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusCreated, toOrderResponse(created))
}

func (h OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) error {
	order, err := h.orderSvc.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusOK, toOrderResponse(order))
}

func (h OrderHandler) CancelOrderByID(w http.ResponseWriter, r *http.Request) error {
	order, err := h.orderSvc.CancelByID(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusOK, toOrderResponse(order))
}

func (h OrderHandler) CompleteOrderByID(w http.ResponseWriter, r *http.Request) error {
	order, err := h.orderSvc.CompleteByID(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusOK, toOrderResponse(order))
}
