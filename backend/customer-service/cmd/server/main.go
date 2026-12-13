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
	"github.com/land-registry/customer-service/internal/blockchain"
	"github.com/land-registry/customer-service/internal/cache"
	"github.com/land-registry/customer-service/internal/config"
	"github.com/land-registry/customer-service/internal/events"
	"github.com/land-registry/customer-service/internal/handler"
	"github.com/land-registry/customer-service/internal/repository"
	"github.com/land-registry/customer-service/internal/routes"
	"github.com/land-registry/customer-service/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatalf("failed to open customer MariaDB: %v", err)
	}
	defer db.Close()

	for i := 0; i < 15; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("waiting for customer-mariadb (%d/15): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("customer-mariadb unreachable: %v", err)
	}

	keydb := cache.NewKeyDBClient(cfg.KeyDBAddr)
	defer keydb.Close()
	if err := keydb.Ping(context.Background()); err != nil {
		log.Printf("warning: keydb ping failed (%v); continuing with DB fallback", err)
	}

	gw, err := blockchain.NewFabricGateway(
		cfg.FabricEnabled, cfg.FabricMSPID, cfg.FabricEndpoint, cfg.FabricHostAlias,
		cfg.FabricTLSCert, cfg.FabricCertPath, cfg.FabricKeyDir, cfg.FabricChannel, cfg.FabricChaincode,
	)
	if err != nil {
		log.Fatalf("failed to initialize Fabric Gateway: %v", err)
	}
	defer gw.Close()

	repo := repository.NewCustomerRepository(db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	listener := events.NewFabricEventListener(gw, repo, keydb)
	listener.Start(ctx)

	svc := service.NewCustomerService(cfg, repo, keydb, gw)
	h := handler.NewCustomerHandler(svc)
	router := routes.SetupRouter(cfg, h)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("customer-service listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
