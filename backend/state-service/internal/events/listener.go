package events

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/land-registry/state-service/internal/blockchain"
	"github.com/land-registry/state-service/internal/model"
	"github.com/land-registry/state-service/internal/repository"
	"github.com/redis/go-redis/v9"
)

type StateEventListener struct {
	gw    blockchain.GatewayClient
	repo  *repository.StateRepository
	keydb *redis.Client
}

func NewStateEventListener(gw blockchain.GatewayClient, repo *repository.StateRepository, keydb *redis.Client) *StateEventListener {
	return &StateEventListener{gw: gw, repo: repo, keydb: keydb}
}

func (l *StateEventListener) Start(ctx context.Context) {
	if !l.gw.Enabled() {
		log.Println("[State EventListener] Fabric disabled; event listener standby")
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
				log.Printf("[State EventListener] event subscription error: %v (retrying in 5s)", err)
				time.Sleep(5 * time.Second)
				continue
			}
			log.Println("[State EventListener] subscribed to Fabric chaincode events")
			for ev := range ch {
				l.handleEvent(ctx, ev.EventName, ev.TransactionID, ev.Payload)
			}
			time.Sleep(3 * time.Second)
		}
	}()
}

func (l *StateEventListener) handleEvent(ctx context.Context, eventName, txID string, payload []byte) {
	log.Printf("[FLOW] [STATE-LISTENER] Fabric event=%s committed (tx=%s)", eventName, txID)
	switch eventName {
	case "TokenTransferred":
		var body struct {
			Transfer model.TransferReview `json:"transfer"`
			Land     model.Land           `json:"land"`
		}
		if err := json.Unmarshal(payload, &body); err == nil {
			body.Transfer.TxID = txID
			body.Land.TxID = txID
			_ = l.repo.UpsertTransferReview(ctx, &body.Transfer)
			_ = l.repo.UpsertLand(ctx, &body.Land)
			if l.keydb != nil {
				_ = l.keydb.Del(ctx, "lands:all", "land:"+body.Land.LandID).Err()
			}
		}
	case "TransferRejected":
		var tr model.TransferReview
		if err := json.Unmarshal(payload, &tr); err == nil {
			tr.TxID = txID
			_ = l.repo.UpsertTransferReview(ctx, &tr)
		}
	}
}
