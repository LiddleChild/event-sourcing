package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/LiddleChild/event-soucing/internal/application/inventory"
	"github.com/LiddleChild/event-soucing/internal/application/order"
	"github.com/LiddleChild/event-soucing/internal/application/product"
	"github.com/LiddleChild/event-soucing/internal/httputil"
	httpapi "github.com/LiddleChild/event-soucing/internal/infrastructure/http"
	"github.com/LiddleChild/event-soucing/internal/infrastructure/redisqueue"
	"github.com/LiddleChild/event-soucing/internal/infrastructure/sqlite"
	"github.com/LiddleChild/event-soucing/internal/middleware"
	"github.com/hibiken/asynq"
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

	queuePublisher := redisqueue.NewPublisher("localhost:6379")

	eventPublisher := redisqueue.NewEventPublisher(queuePublisher)

	productDatabase := sqlite.NewProductDatabase(db)
	eventDatabase := sqlite.NewEventDatabase(db)
	inventoryProjectionDatabase := sqlite.NewInventoryProjectionDatabase(db)
	orderProjectionDatabase := sqlite.NewOrderProjectionDatabase(db)

	productService := product.NewService(eventDatabase, productDatabase, eventPublisher)
	orderService := order.NewService(db, eventDatabase, productDatabase, eventPublisher, orderProjectionDatabase)
	inventoryService := inventory.NewService(eventDatabase, inventoryProjectionDatabase, eventPublisher)

	// queue

	eventConsumer := redisqueue.NewEventConsumer(inventoryService, orderService)

	queueMux := asynq.NewServeMux()

	queueMux.HandleFunc(redisqueue.TaskNameEvent, eventConsumer.Handle)

	// HTTP

	productHandler := httpapi.NewProductHandler(productService)
	orderHandler := httpapi.NewOrderHandler(orderService)
	inventoryHandler := httpapi.NewInventoryHandler(inventoryService)

	httpMux := http.NewServeMux()

	httpMux.Handle("POST /products", httputil.WrapHandler(productHandler.CreateProduct))
	httpMux.Handle("GET /products", httputil.WrapHandler(productHandler.ListProducts))
	httpMux.Handle("GET /products/{id}", httputil.WrapHandler(productHandler.GetProductByID))
	httpMux.Handle("PUT /products/{id}", httputil.WrapHandler(productHandler.UpdateProductByID))
	httpMux.Handle("DELETE /products/{id}", httputil.WrapHandler(productHandler.DeleteProductByID))

	httpMux.Handle("POST /orders", httputil.WrapHandler(orderHandler.CreateOrder))
	httpMux.Handle("PATCH /orders/{id}/cancel", httputil.WrapHandler(orderHandler.CancelOrderByID))
	httpMux.Handle("PATCH /orders/{id}/complete", httputil.WrapHandler(orderHandler.CompleteOrderByID))
	httpMux.Handle("GET /orders/{id}", httputil.WrapHandler(orderHandler.GetOrderByID))
	httpMux.Handle("GET /orders", httputil.WrapHandler(orderHandler.ListOrder))

	httpMux.Handle("GET /inventories", httputil.WrapHandler(inventoryHandler.ListInventory))
	httpMux.Handle("GET /inventories/{id}", httputil.WrapHandler(inventoryHandler.GetInventoryByID))
	httpMux.Handle("PATCH /inventories/{id}/receive", httputil.WrapHandler(inventoryHandler.ReceiveInventory))

	termCh := make(chan os.Signal, 1)
	signal.Notify(termCh, syscall.SIGINT, syscall.SIGTERM)

	queueConsumer := redisqueue.NewConsumer("localhost:6379")

	srv := http.Server{
		Addr:    ":8080",
		Handler: middleware.Logger(httpMux),
	}

	go func() {
		if err := queueConsumer.Run(queueMux); err != nil {
			slog.Error(err.Error())
		}
	}()

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			slog.Error(err.Error())
		}
	}()

	<-termCh

	srv.Shutdown(context.Background())
	queueConsumer.Shutdown()

	return nil
}
