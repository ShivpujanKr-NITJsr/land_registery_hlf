package events

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/land-registry/customer-service/internal/blockchain"
	"github.com/land-registry/customer-service/internal/cache"
	"github.com/land-registry/customer-service/internal/model"
	"github.com/land-registry/customer-service/internal/repository"
)

// FabricEventListener listens to committed Fabric chaincode events and updates MariaDB + KeyDB.
type FabricEventListener struct {
	gw    blockchain.GatewayClient
	repo  *repository.CustomerRepository
	keydb *cache.KeyDBClient
}

func NewFabricEventListener(gw blockchain.GatewayClient, repo *repository.CustomerRepository, keydb *cache.KeyDBClient) *FabricEventListener {
	return &FabricEventListener{gw: gw, repo: repo, keydb: keydb}
}

func (l *FabricEventListener) Start(ctx context.Context) {
	if !l.gw.Enabled() {
		log.Println("[Customer EventListener] Fabric disabled; event listener standby")
		return
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			eventsCh, err := l.gw.ChaincodeEvents(ctx)
			if err != nil {
				log.Printf("[Customer EventListener] failed to subscribe to chaincode events: %v (retrying in 5s)", err)
				time.Sleep(5 * time.Second)
				continue
			}

			log.Println("[Customer EventListener] subscribed to Fabric chaincode events")
			for ev := range eventsCh {
				l.handleEvent(ctx, ev.EventName, ev.Payload)
			}
			time.Sleep(3 * time.Second)
		}
	}()
}

func (l *FabricEventListener) handleEvent(ctx context.Context, eventName string, payload []byte) {
	log.Printf("[FLOW] [CUSTOMER-LISTENER] Fabric event=%s -> synced MariaDB & cleared KeyDB cache", eventName)
	switch eventName {
	case "LandCreated":
		var body struct {
			Land   model.Land        `json:"land"`
			Token  model.LandToken   `json:"token"`
			Tokens []model.LandToken `json:"tokens"`
		}
		if err := json.Unmarshal(payload, &body); err == nil {
			_ = l.repo.UpsertLand(ctx, &body.Land)
			keys := []string{"lands:all", "land:" + body.Land.LandID}
			if len(body.Tokens) > 0 {
				for i := range body.Tokens {
					_ = l.repo.UpsertToken(ctx, &body.Tokens[i])
					keys = append(keys, "tokens:owner:"+body.Tokens[i].OwnerID)
				}
			} else if body.Token.TokenID != "" {
				_ = l.repo.UpsertToken(ctx, &body.Token)
				keys = append(keys, "tokens:owner:"+body.Token.OwnerID)
			}
			_ = l.keydb.Delete(ctx, keys...)
		}
	case "LandListed":
		var body struct {
			LandID        string  `json:"landId"`
			PricePerToken float64 `json:"pricePerToken"`
			TokenAmount   int64   `json:"tokenAmount"`
		}
		if err := json.Unmarshal(payload, &body); err == nil {
			if land, err := l.repo.GetLandByID(ctx, body.LandID); err == nil && land != nil {
				land.PricePerToken = body.PricePerToken
				land.AvailableTokens += body.TokenAmount
				land.Status = "LISTED_FOR_SALE"
				_ = l.repo.UpsertLand(ctx, land)
			}
			_ = l.keydb.Delete(ctx, "lands:all", "land:"+body.LandID)
		}
	case "TransferInitiated", "TransferStateApproved", "TransferRejected":
		var tr model.TransferRequest
		if err := json.Unmarshal(payload, &tr); err == nil {
			_ = l.repo.UpsertTransfer(ctx, &tr)
			_ = l.keydb.Delete(ctx, "lands:all", "land:"+tr.LandID, "tokens:owner:"+tr.FromOwnerID, "tokens:owner:"+tr.ToOwnerID)
		}
	case "TokenTransferred":
		var body struct {
			Transfer    model.TransferRequest `json:"transfer"`
			Land        model.Land            `json:"land"`
			SellerToken model.LandToken       `json:"sellerToken"`
			BuyerToken  model.LandToken       `json:"buyerToken"`
		}
		if err := json.Unmarshal(payload, &body); err == nil {
			_ = l.repo.UpsertTransfer(ctx, &body.Transfer)
			_ = l.repo.UpsertLand(ctx, &body.Land)
			_ = l.repo.UpsertToken(ctx, &body.SellerToken)
			_ = l.repo.UpsertToken(ctx, &body.BuyerToken)
			_ = l.keydb.Delete(ctx,
				"lands:all",
				"land:"+body.Land.LandID,
				"tokens:owner:"+body.SellerToken.OwnerID,
				"tokens:owner:"+body.BuyerToken.OwnerID,
			)
		}
	}
}
