package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/LiddleChild/event-soucing/internal/apperror"
	"github.com/LiddleChild/event-soucing/internal/application/inventory"
	"github.com/LiddleChild/event-soucing/internal/httputil"
	"github.com/LiddleChild/event-soucing/internal/validator"
)

type InventoryHandler struct {
	inventorySvc inventory.Service
}

func NewInventoryHandler(inventorySvc inventory.Service) InventoryHandler {
	return InventoryHandler{inventorySvc: inventorySvc}
}

func (h InventoryHandler) ListInventory(w http.ResponseWriter, r *http.Request) error {
	inventories, err := h.inventorySvc.List(r.Context())
	if err != nil {
		return err
	}

	data := make([]Inventory, 0, len(inventories))
	for _, inventory := range inventories {
		data = append(data, toInventory(inventory))
	}

	return httputil.WriteResponse(w, http.StatusOK, InventoryList{
		Data: data,
	})
}

func (h InventoryHandler) GetInventoryByID(w http.ResponseWriter, r *http.Request) error {
	inventory, err := h.inventorySvc.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return httputil.WriteResponse(w, http.StatusOK, toInventory(inventory))
}

func (h InventoryHandler) ReceiveInventory(w http.ResponseWriter, r *http.Request) error {
	var req ReceiveInventoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	if err := validator.ValidateStruct(req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	if err := h.inventorySvc.Receive(r.Context(), inventory.ReceivedCommand{
		ProductID: r.PathValue("id"),
		Amount:    req.Amount,
	}); err != nil {
		return err
	}

	return httputil.WriteMessage(w, http.StatusOK, "received")
}
