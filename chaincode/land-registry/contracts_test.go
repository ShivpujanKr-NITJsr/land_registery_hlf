package main

import (
	"crypto/x509"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hyperledger/fabric-chaincode-go/v2/pkg/cid"
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
	"github.com/land-registry/chaincode/contracts"
	"github.com/land-registry/chaincode/utils"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type mockClientIdentity struct {
	mspID string
}

func (m *mockClientIdentity) GetID() (string, error)                          { return "id-" + m.mspID, nil }
func (m *mockClientIdentity) GetMSPID() (string, error)                       { return m.mspID, nil }
func (m *mockClientIdentity) GetAttributeValue(string) (string, bool, error)  { return "", false, nil }
func (m *mockClientIdentity) AssertAttributeValue(string, string) error     { return nil }
func (m *mockClientIdentity) GetX509Certificate() (*x509.Certificate, error) { return nil, nil }

type mockQueryIterator struct {
	items []*queryresult.KV
	idx   int
}

func (it *mockQueryIterator) HasNext() bool { return it.idx < len(it.items) }
func (it *mockQueryIterator) Next() (*queryresult.KV, error) {
	item := it.items[it.idx]
	it.idx++
	return item, nil
}
func (it *mockQueryIterator) Close() error { return nil }

type mockStub struct {
	shim.ChaincodeStubInterface
	state  map[string][]byte
	events map[string][]byte
	txID   string
}

func newMockStub() *mockStub {
	return &mockStub{
		state:  make(map[string][]byte),
		events: make(map[string][]byte),
		txID:   "tx-test-001",
	}
}

func (s *mockStub) GetTxID() string { return s.txID }
func (s *mockStub) GetTxTimestamp() (*timestamppb.Timestamp, error) {
	return &timestamppb.Timestamp{Seconds: 1700000000, Nanos: 0}, nil
}
func (s *mockStub) GetState(key string) ([]byte, error) {
	val, ok := s.state[key]
	if !ok {
		return nil, nil
	}
	return val, nil
}
func (s *mockStub) PutState(key string, value []byte) error {
	cp := make([]byte, len(value))
	copy(cp, value)
	s.state[key] = cp
	return nil
}
func (s *mockStub) SetEvent(name string, payload []byte) error {
	s.events[name] = payload
	return nil
}
func (s *mockStub) GetQueryResult(query string) (shim.StateQueryIteratorInterface, error) {
	var q struct {
		Selector map[string]string `json:"selector"`
	}
	_ = json.Unmarshal([]byte(query), &q)

	var items []*queryresult.KV
	for k, v := range s.state {
		var doc map[string]interface{}
		if err := json.Unmarshal(v, &doc); err != nil {
			continue
		}
		match := true
		for sk, sv := range q.Selector {
			if val, ok := doc[sk]; !ok || strings.TrimSpace(sv) != val {
				match = false
				break
			}
		}
		if match {
			items = append(items, &queryresult.KV{Key: k, Value: v})
		}
	}
	return &mockQueryIterator{items: items}, nil
}

type mockTxContext struct {
	contractapi.TransactionContext
	stub     *mockStub
	identity *mockClientIdentity
}

func newMockContext(stub *mockStub, mspID string) *mockTxContext {
	return &mockTxContext{
		stub:     stub,
		identity: &mockClientIdentity{mspID: mspID},
	}
}

func (c *mockTxContext) GetStub() shim.ChaincodeStubInterface { return c.stub }
func (c *mockTxContext) GetClientIdentity() cid.ClientIdentity {
	return c.identity
}

func TestStateAndOperatorContractsLifecycle(t *testing.T) {
	stub := newMockStub()
	stateContract := contracts.NewStateContract()
	operatorContract := contracts.NewOperatorContract()

	stateCtx := newMockContext(stub, utils.StateGovMSP)
	operatorCtx := newMockContext(stub, utils.LandOperatorMSP)

	// 1. Land creation MUST fail when invoked by LandOperatorMSP (even via OperatorContract or StateContract)
	_, err := operatorContract.CreateLand(
		operatorCtx, "LAND-001", "P-101", "S-101", "Green Valley Plot",
		"Plot 12, Sector 4", "Austin", "Texas", 5000, 250000, 2500, 100,
		"CUST-ALICE", "Alice",
	)
	require.Error(t, err)
	require.Contains(t, err.Error(), "StateGovMSP")

	// 2. Land creation succeeds when invoked by StateGovMSP and mints LandTokens
	land, err := stateContract.CreateLand(
		stateCtx, "LAND-001", "P-101", "S-101", "Green Valley Plot",
		"Plot 12, Sector 4", "Austin", "Texas", 5000, 250000, 2500, 100,
		"CUST-ALICE", "Alice",
	)
	require.NoError(t, err)
	require.Equal(t, int64(100), land.TotalTokens)
	require.Equal(t, "LND-P-101", land.TokenSymbol)
	require.NotNil(t, stub.events[utils.EventLandCreated])

	aliceTokens, err := stateContract.GetTokensByOwner(stateCtx, "CUST-ALICE")
	require.NoError(t, err)
	require.Len(t, aliceTokens, 1)
	require.Equal(t, int64(100), aliceTokens[0].Balance)

	// 3. Initiate transfer of 40 tokens from Alice to Bob
	tr, err := stateContract.InitiateTransfer(
		stateCtx, "TRF-001", "LAND-001", "CUST-ALICE", "CUST-BOB", "Bob", 40, 100000, utils.TransferTypeBuy, "PAY-001",
	)
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusInitiated, tr.Status)
	require.Equal(t, "HELD", tr.PaymentStatus)

	// Alice's balance should have 60 active and 40 locked
	aliceTokens, err = stateContract.GetTokensByOwner(stateCtx, "CUST-ALICE")
	require.NoError(t, err)
	require.Equal(t, int64(60), aliceTokens[0].Balance)
	require.Equal(t, int64(40), aliceTokens[0].LockedBalance)

	// 4. Operator cannot skip State approval
	_, err = operatorContract.VerifyAndTransferTokens(operatorCtx, "TRF-001", "OP-ADMIN-1", "Trying early")
	require.Error(t, err)

	// 5. Operator cannot call StateContract.ApproveTransfer
	_, err = stateContract.ApproveTransfer(operatorCtx, "TRF-001", "OP-ADMIN-1", "Spoof")
	require.Error(t, err)

	// 6. StateGov approves transfer
	tr, err = stateContract.ApproveTransfer(stateCtx, "TRF-001", "STATE-ADMIN-1", "Title deeds verified")
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusStateApproved, tr.Status)

	// 7. StateGov cannot execute final token transfer (LandOperatorMSP only)
	_, err = operatorContract.VerifyAndTransferTokens(stateCtx, "TRF-001", "STATE-ADMIN-1", "Wrong org")
	require.Error(t, err)

	// 8. LandOperator verifies and executes token transfer
	stub.txID = "tx-commit-999"
	tr, err = operatorContract.VerifyAndTransferTokens(operatorCtx, "TRF-001", "OP-ADMIN-1", "Survey & stamp verified")
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusCompleted, tr.Status)
	require.Equal(t, "SETTLED", tr.PaymentStatus)
	require.NotNil(t, stub.events[utils.EventTokenTransferred])

	// Verify final token balances
	aliceTokens, err = operatorContract.GetTokensByOwner(operatorCtx, "CUST-ALICE")
	require.NoError(t, err)
	require.Equal(t, int64(60), aliceTokens[0].Balance)
	require.Equal(t, int64(0), aliceTokens[0].LockedBalance)

	bobTokens, err := operatorContract.GetTokensByOwner(operatorCtx, "CUST-BOB")
	require.NoError(t, err)
	require.Len(t, bobTokens, 1)
	require.Equal(t, int64(40), bobTokens[0].Balance)
}

func TestRejectTransferUnlocksTokens(t *testing.T) {
	stub := newMockStub()
	stateContract := contracts.NewStateContract()
	stateCtx := newMockContext(stub, utils.StateGovMSP)

	_, err := stateContract.CreateLand(
		stateCtx, "LAND-002", "P-202", "S-202", "Riverfront",
		"Plot 7", "Dallas", "Texas", 3000, 150000, 1500, 100,
		"CUST-ALICE", "Alice",
	)
	require.NoError(t, err)

	_, err = stateContract.InitiateTransfer(
		stateCtx, "TRF-002", "LAND-002", "CUST-ALICE", "CUST-BOB", "Bob", 25, 37500, utils.TransferTypeBuy, "PAY-002",
	)
	require.NoError(t, err)

	tr, err := stateContract.RejectTransfer(stateCtx, "TRF-002", "STATE-ADMIN-1", "Missing tax clearance")
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusRejected, tr.Status)
	require.Equal(t, "REFUNDED", tr.PaymentStatus)

	aliceTokens, err := stateContract.GetTokensByOwner(stateCtx, "CUST-ALICE")
	require.NoError(t, err)
	require.Equal(t, int64(100), aliceTokens[0].Balance)
	require.Equal(t, int64(0), aliceTokens[0].LockedBalance)
}
