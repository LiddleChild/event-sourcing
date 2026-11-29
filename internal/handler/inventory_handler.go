package handler

import (
	"net/http"

	"github.com/LiddleChild/event-soucing/internal/application/inventory"
	"github.com/LiddleChild/event-soucing/internal/httputil"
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
