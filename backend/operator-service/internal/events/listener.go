package events

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/land-registry/operator-service/internal/blockchain"
	"github.com/land-registry/operator-service/internal/model"
	"github.com/land-registry/operator-service/internal/repository"
	"github.com/redis/go-redis/v9"
)

type OperatorEventListener struct {
	gw    blockchain.GatewayClient
	repo  *repository.OperatorRepository
	keydb *redis.Client
}

func NewOperatorEventListener(gw blockchain.GatewayClient, repo *repository.OperatorRepository, keydb *redis.Client) *OperatorEventListener {
	return &OperatorEventListener{gw: gw, repo: repo, keydb: keydb}
}

func (l *OperatorEventListener) Start(ctx context.Context) {
	if !l.gw.Enabled() {
		log.Println("[Operator EventListener] Fabric disabled; event listener standby")
		return
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			ch, err := l.gw.ChaincodeEvents(ctx)
			if err != nil {
				log.Printf("[Operator EventListener] subscription failed: %v (retrying in 5s)", err)
				time.Sleep(5 * time.Second)
				continue
			}

			log.Println("[Operator EventListener] subscribed to Fabric chaincode events")
			for ev := range ch {
				log.Printf("[FLOW] [FABRIC] BLOCK #%d COMMITTED | Event=%s | Tx=%s", ev.BlockNumber, ev.EventName, ev.TransactionID)
				_ = l.repo.InsertLedgerEvent(ctx, ev.EventName, ev.TransactionID, ev.BlockNumber, string(ev.Payload))

				if ev.EventName == "TokenTransferred" {
					var body struct {
						Transfer model.OperatorTransferItem `json:"transfer"`
					}
					if json.Unmarshal(ev.Payload, &body) == nil {
						body.Transfer.TxID = ev.TransactionID
						_ = l.repo.UpsertTransfer(ctx, &body.Transfer)
					}
					if l.keydb != nil {
						_ = l.keydb.Del(ctx, "lands:all").Err()
					}
				}
			}
			time.Sleep(3 * time.Second)
		}
	}()
}
