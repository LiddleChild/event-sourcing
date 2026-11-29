package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/LiddleChild/event-soucing/internal/application/inventory"
	"github.com/LiddleChild/event-soucing/internal/application/order"
	"github.com/LiddleChild/event-soucing/internal/application/product"
	"github.com/LiddleChild/event-soucing/internal/handler"
	"github.com/LiddleChild/event-soucing/internal/httputil"
	"github.com/LiddleChild/event-soucing/internal/infrastructure/sqlite"
	"github.com/LiddleChild/event-soucing/internal/middleware"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("error occured", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	db, err := sqlite.New("data/sqlite.database")
	if err != nil {
		return err
	}
	defer db.Close()

	productDatabase := sqlite.NewProductDatabase(db)
	eventDatabase := sqlite.NewEventDatabase(db)

	productService := product.NewService(eventDatabase, productDatabase)
	orderService := order.NewService(db, eventDatabase, productDatabase)
	inventoryService := inventory.NewService(eventDatabase)

	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)
	inventoryHandler := handler.NewInventoryHandler(inventoryService)

	mux := http.NewServeMux()

	mux.Handle("POST /products", httputil.WrapHandler(productHandler.CreateProduct))
	mux.Handle("GET /products", httputil.WrapHandler(productHandler.ListProducts))
	mux.Handle("GET /products/{id}", httputil.WrapHandler(productHandler.GetProductByID))
	mux.Handle("PUT /products/{id}", httputil.WrapHandler(productHandler.UpdateProductByID))
	mux.Handle("DELETE /products/{id}", httputil.WrapHandler(productHandler.DeleteProductByID))

	mux.Handle("POST /orders", httputil.WrapHandler(orderHandler.CreateOrder))
	mux.Handle("PATCH /orders/{id}/cancel", httputil.WrapHandler(orderHandler.CancelOrderByID))
	mux.Handle("PATCH /orders/{id}/complete", httputil.WrapHandler(orderHandler.CompleteOrderByID))
	mux.Handle("GET /orders/{id}", httputil.WrapHandler(orderHandler.GetOrderByID))
	mux.Handle("GET /orders", httputil.WrapHandler(orderHandler.ListOrder))

	mux.Handle("GET /inventories", httputil.WrapHandler(inventoryHandler.ListInventory))
	mux.Handle("PATCH /inventories/{id}/receive", httputil.WrapHandler(inventoryHandler.ReceiveInventory))

	srv := http.Server{
		Addr:    ":8080",
		Handler: middleware.Logger(mux),
	}

	return srv.ListenAndServe()
}
