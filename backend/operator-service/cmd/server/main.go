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
	"github.com/land-registry/operator-service/internal/blockchain"
	"github.com/land-registry/operator-service/internal/config"
	"github.com/land-registry/operator-service/internal/events"
	"github.com/land-registry/operator-service/internal/handler"
	"github.com/land-registry/operator-service/internal/repository"
	"github.com/land-registry/operator-service/internal/routes"
	"github.com/land-registry/operator-service/internal/service"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("mysql", cfg.DBDSN)
	if err != nil {
		log.Fatalf("failed to open operator MariaDB: %v", err)
	}
	defer db.Close()

	for i := 0; i < 15; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("waiting for operator-mariadb (%d/15): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("operator-mariadb unreachable: %v", err)
	}

	keydb := redis.NewClient(&redis.Options{Addr: cfg.KeyDBAddr})
	defer keydb.Close()

	gw, err := blockchain.NewFabricGateway(
		cfg.FabricEnabled, cfg.FabricMSPID, cfg.FabricEndpoint, cfg.FabricHostAlias,
		cfg.FabricTLSCert, cfg.FabricCertPath, cfg.FabricKeyDir, cfg.FabricChannel, cfg.FabricChaincode,
	)
	if err != nil {
		log.Fatalf("failed to initialize Operator Fabric Gateway: %v", err)
	}
	defer gw.Close()

	repo := repository.NewOperatorRepository(db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	svc := service.NewOperatorService(cfg, repo, gw, keydb)
	if err := svc.SeedDefaultAdmin(ctx); err != nil {
		log.Printf("warning: failed to seed operator admin: %v", err)
	}

	listener := events.NewOperatorEventListener(gw, repo, keydb)
	listener.Start(ctx)

	h := handler.NewOperatorHandler(svc)
	router := routes.SetupRouter(cfg, h)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		log.Printf("operator-service listening on :%s", cfg.Port)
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
