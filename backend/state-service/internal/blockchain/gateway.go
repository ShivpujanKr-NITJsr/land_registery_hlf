package blockchain

import (
	"context"
	"crypto/x509"
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type GatewayClient interface {
	Enabled() bool
	Evaluate(ctx context.Context, contractFn string, args ...string) ([]byte, error)
	Submit(ctx context.Context, contractFn string, args ...string) ([]byte, string, error)
	ChaincodeEvents(ctx context.Context) (<-chan *client.ChaincodeEvent, error)
	Close() error
}

type FabricGateway struct {
	enabled   bool
	mspID     string
	channel   string
	conn      *grpc.ClientConn
	gw        *client.Gateway
	network   *client.Network
	contract  *client.Contract
	chaincode string
}

func NewFabricGateway(enabled bool, mspID, endpoint, hostAlias, tlsCertPath, certPath, keyDir, channelName, chaincodeName string) (*FabricGateway, error) {
	if !enabled {
		return &FabricGateway{enabled: false}, nil
	}

	tlsCertPEM, err := os.ReadFile(tlsCertPath)
	if err != nil {
		return nil, fmt.Errorf("read TLS cert %s: %w", tlsCertPath, err)
	}
	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(tlsCertPEM) {
		return nil, fmt.Errorf("failed to append TLS cert")
	}
	creds := credentials.NewClientTLSFromCert(certPool, hostAlias)
	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("dial peer %s: %w", endpoint, err)
	}

	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("read client cert %s: %w", certPath, err)
	}
	cert, err := identity.CertificateFromPEM(certPEM)
	if err != nil {
		conn.Close()
		return nil, err
	}
	id, err := identity.NewX509Identity(mspID, cert)
	if err != nil {
		conn.Close()
		return nil, err
	}

	keyFiles, err := os.ReadDir(keyDir)
	if err != nil || len(keyFiles) == 0 {
		conn.Close()
		return nil, fmt.Errorf("read private key dir %s: %w", keyDir, err)
	}
	keyPEM, err := os.ReadFile(path.Join(keyDir, keyFiles[0].Name()))
	if err != nil {
		conn.Close()
		return nil, err
	}
	privKey, err := identity.PrivateKeyFromPEM(keyPEM)
	if err != nil {
		conn.Close()
		return nil, err
	}
	sign, err := identity.NewPrivateKeySign(privKey)
	if err != nil {
		conn.Close()
		return nil, err
	}

	gw, err := client.Connect(
		id,
		client.WithSign(sign),
		client.WithClientConnection(conn),
		client.WithEvaluateTimeout(fabricTimeoutOr(10*time.Second)),
		client.WithEndorseTimeout(fabricTimeoutOr(20*time.Second)),
		client.WithSubmitTimeout(fabricTimeoutOr(20*time.Second)),
		client.WithCommitStatusTimeout(fabricTimeoutOr(60*time.Second)),
	)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("connect fabric gateway: %w", err)
	}

	network := gw.GetNetwork(channelName)
	contract := network.GetContract(chaincodeName)

	return &FabricGateway{
		enabled:   true,
		mspID:     mspID,
		channel:   channelName,
		conn:      conn,
		gw:        gw,
		network:   network,
		contract:  contract,
		chaincode: chaincodeName,
	}, nil
}

func fabricTimeoutOr(fallback time.Duration) time.Duration {
	if v := os.Getenv("FABRIC_TIMEOUT_SECONDS"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
			d := time.Duration(secs) * time.Second
			if d > fallback {
				return d
			}
		}
	}
	return fallback
}

func (f *FabricGateway) Enabled() bool { return f.enabled }

func (f *FabricGateway) Evaluate(ctx context.Context, contractFn string, args ...string) ([]byte, error) {
	if !f.enabled {
		return nil, fmt.Errorf("fabric gateway is disabled")
	}
	return f.contract.EvaluateWithContext(ctx, contractFn, client.WithArguments(args...))
}

func (f *FabricGateway) Submit(ctx context.Context, contractFn string, args ...string) ([]byte, string, error) {
	if !f.enabled {
		return nil, "", fmt.Errorf("fabric gateway is disabled")
	}
	log.Printf("[FLOW] [HLF] 1. Proposal Created -> Org=%s | Channel=%s | Chaincode=%s | Fn=%s", f.mspID, f.channel, f.chaincode, contractFn)
	proposal, err := f.contract.NewProposal(contractFn, client.WithArguments(args...))
	if err != nil {
		return nil, "", err
	}
	log.Printf("[FLOW] [HLF] 2. Endorsing on Peers -> Sending %s proposal to StateGov & LandOperator peers (RWSet simulation)", contractFn)
	tx, err := proposal.EndorseWithContext(ctx)
	if err != nil {
		log.Printf("[FLOW] [HLF] Endorsement FAILED for %s: %v", contractFn, err)
		return nil, "", err
	}
	result := tx.Result()
	log.Printf("[FLOW] [HLF] 3. Submitting to Raft Orderer -> Both peers endorsed %s (Tx=%s) -> ordering block", contractFn, tx.TransactionID())
	commit, err := tx.SubmitWithContext(ctx)
	if err != nil {
		return nil, "", err
	}
	status, err := commit.StatusWithContext(ctx)
	if err != nil {
		return nil, "", err
	}
	if !status.Successful {
		return nil, "", fmt.Errorf("transaction %s failed commit with validation code %d", status.TransactionID, status.Code)
	}
	log.Printf("[FLOW] [HLF] 4. Committed on Both Peers -> Block #%d | CouchDB updated | Tx=%s | VALID", status.BlockNumber, status.TransactionID)
	return result, status.TransactionID, nil
}

func (f *FabricGateway) ChaincodeEvents(ctx context.Context) (<-chan *client.ChaincodeEvent, error) {
	if !f.enabled {
		return nil, fmt.Errorf("fabric gateway is disabled")
	}
	return f.network.ChaincodeEvents(ctx, f.chaincode)
}

func (f *FabricGateway) Close() error {
	if f.gw != nil {
		f.gw.Close()
	}
	if f.conn != nil {
		return f.conn.Close()
	}
	return nil
}
