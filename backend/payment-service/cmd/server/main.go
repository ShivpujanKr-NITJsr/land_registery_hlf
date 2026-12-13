package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	_ "github.com/go-sql-driver/mysql"
	"github.com/land-registry/payment-service/internal/config"
	"github.com/land-registry/payment-service/internal/handler"
	"github.com/land-registry/payment-service/internal/provider"
	"github.com/land-registry/payment-service/internal/routes"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatalf("failed to open payment MariaDB: %v", err)
	}
	defer db.Close()

	for i := 0; i < 15; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("waiting for payment-mariadb (%d/15): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("payment-mariadb unreachable: %v", err)
	}

	// Pluggable provider: swap MockPaymentProvider for Stripe/Razorpay/UPI later.
	prov := provider.NewMockPaymentProvider(db)
	h := handler.NewPaymentHandler(prov)
	router := routes.SetupRouter(cfg, h)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("payment-service (%s) listening on :%s", prov.Name(), cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
