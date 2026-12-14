package main

import (
	"crypto/x509"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/hyperledger/fabric-chaincode-go/v2/pkg/cid"
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
	"github.com/land-registry/chaincode/contracts"
	"github.com/land-registry/chaincode/models"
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

func TestStateAndOperatorContractsHierarchyAndHistory(t *testing.T) {
	stub := newMockStub()
	stateContract := contracts.NewStateContract()
	operatorContract := contracts.NewOperatorContract()

	stateCtx := newMockContext(stub, utils.StateGovMSP)
	operatorCtx := newMockContext(stub, utils.LandOperatorMSP)

	// Build 12 historical paper-era owners + Father + 4 Sons co-ownership hierarchy
	var prevOwners []models.OwnershipHistoryRecord
	for i := 1; i <= 12; i++ {
		prevOwners = append(prevOwners, models.OwnershipHistoryRecord{
			OwnerID:       fmt.Sprintf("HIST-%02d", i),
			OwnerName:     fmt.Sprintf("Past Owner %d", i),
			Relation:      "PREVIOUS_DEED_HOLDER",
			TokensHeld:    100,
			SharePercent:  100,
			DeedNumber:    fmt.Sprintf("DEED-19%02d", 80+i),
			AcquiredAt:    "2000-01-01T00:00:00Z",
			TransferredAt: "2005-01-01T00:00:00Z",
			TxID:          fmt.Sprintf("legacy-%d", i),
		})
	}

	input := models.CreateLandInput{
		LandID:            "LAND-001",
		ParcelNumber:      "P-101",
		SurveyNumber:      "S-101",
		KhataNumber:       "KH-44",
		KhesraNumber:      "KS-889",
		DeedNumber:        "DEED-2026-001",
		RegistryOffice:    "Sub-Registrar Sadar",
		LandType:          "RESIDENTIAL",
		Title:             "Patel Family Ancestral Plot",
		Location:          "Plot 12, Sector 4",
		Circle:            "Patna Sadar",
		District:          "Patna",
		State:             "Bihar",
		PinCode:           "800001",
		AreaSqFt:          5000,
		AreaUnit:          "SQ_FT",
		Boundaries:        models.LandBoundaries{North: "Road 20ft", South: "Plot 13", East: "Park", West: "Plot 11"},
		EncumbranceStatus: "CLEAR",
		Valuation:         250000,
		PricePerToken:     2500,
		TotalTokens:       100,
		CurrentOwners: []models.CurrentOwnerShare{
			{OwnerID: "CUST-FATHER", OwnerName: "Ramesh Patel", Relation: "FATHER", Tokens: 40},
			{OwnerID: "CUST-SON1", OwnerName: "Amit Patel", Relation: "SON", ParentOwnerID: "CUST-FATHER", Tokens: 15},
			{OwnerID: "CUST-SON2", OwnerName: "Sumit Patel", Relation: "SON", ParentOwnerID: "CUST-FATHER", Tokens: 15},
			{OwnerID: "CUST-SON3", OwnerName: "Rohit Patel", Relation: "SON", ParentOwnerID: "CUST-FATHER", Tokens: 15},
			{OwnerID: "CUST-SON4", OwnerName: "Mohit Patel", Relation: "SON", ParentOwnerID: "CUST-FATHER", Tokens: 15},
		},
		PreviousOwners: prevOwners,
	}
	payloadBytes, err := json.Marshal(input)
	require.NoError(t, err)

	// 1. Land creation MUST fail when invoked by LandOperatorMSP
	_, err = operatorContract.CreateLand(operatorCtx, string(payloadBytes))
	require.Error(t, err)
	require.Contains(t, err.Error(), "StateGovMSP")

	// 2. Land creation succeeds when invoked by StateGovMSP and mints tokens for all 5 family co-owners
	land, err := stateContract.CreateLand(stateCtx, string(payloadBytes))
	require.NoError(t, err)
	require.Equal(t, "KH-44", land.KhataNumber)
	require.Equal(t, "Road 20ft", land.Boundaries.North)
	require.Len(t, land.PreviousOwners, 12)
	require.Len(t, land.CurrentOwners, 5)
	require.Equal(t, "CUST-FATHER", land.OwnerID)

	son1Tokens, err := stateContract.GetTokensByOwner(stateCtx, "CUST-SON1")
	require.NoError(t, err)
	require.Len(t, son1Tokens, 1)
	require.Equal(t, int64(15), son1Tokens[0].Balance)

	// 3. Son1 sells ALL 15 of his tokens to Bob
	tr, err := stateContract.InitiateTransfer(
		stateCtx, "TRF-001", "LAND-001", "CUST-SON1", "CUST-BOB", "Bob Buyer",
		15, 37500, utils.TransferTypeBuy, "PAY-001", "BUYER", "", "DEED-SALE-001",
	)
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusInitiated, tr.Status)
	require.Equal(t, "HELD", tr.PaymentStatus)

	// 4. Operator cannot skip State approval
	_, err = operatorContract.VerifyAndTransferTokens(operatorCtx, "TRF-001", "OP-ADMIN-1", "Early")
	require.Error(t, err)

	// 5. StateGov approves transfer
	tr, err = stateContract.ApproveTransfer(stateCtx, "TRF-001", "STATE-ADMIN-1", "Title deeds verified")
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusStateApproved, tr.Status)

	// 6. LandOperator verifies and executes token transfer
	stub.txID = "tx-commit-999"
	tr, err = operatorContract.VerifyAndTransferTokens(operatorCtx, "TRF-001", "OP-ADMIN-1", "Survey & stamp verified")
	require.NoError(t, err)
	require.Equal(t, utils.TransferStatusCompleted, tr.Status)
	require.Equal(t, "SETTLED", tr.PaymentStatus)

	// Verify Son1 exited into PreviousOwners[] (now 13) and Bob entered CurrentOwners[] (still 5)
	updatedLand, err := operatorContract.GetLand(operatorCtx, "LAND-001")
	require.NoError(t, err)
	require.Len(t, updatedLand.PreviousOwners, 13)
	require.Equal(t, "CUST-SON1", updatedLand.PreviousOwners[12].OwnerID)
	require.Len(t, updatedLand.CurrentOwners, 5)

	bobTokens, err := operatorContract.GetTokensByOwner(operatorCtx, "CUST-BOB")
	require.NoError(t, err)
	require.Len(t, bobTokens, 1)
	require.Equal(t, int64(15), bobTokens[0].Balance)
}

func TestRejectTransferUnlocksTokens(t *testing.T) {
	stub := newMockStub()
	stateContract := contracts.NewStateContract()
	stateCtx := newMockContext(stub, utils.StateGovMSP)

	input := models.CreateLandInput{
		LandID:        "LAND-002",
		ParcelNumber:  "P-202",
		SurveyNumber:  "S-202",
		Title:         "Riverfront",
		Location:      "Plot 7",
		District:      "Dallas",
		State:         "Texas",
		AreaSqFt:      3000,
		Valuation:     150000,
		PricePerToken: 1500,
		TotalTokens:   100,
		OwnerID:       "CUST-ALICE",
		OwnerName:     "Alice",
	}
	b, _ := json.Marshal(input)
	_, err := stateContract.CreateLand(stateCtx, string(b))
	require.NoError(t, err)

	_, err = stateContract.InitiateTransfer(
		stateCtx, "TRF-002", "LAND-002", "CUST-ALICE", "CUST-BOB", "Bob",
		25, 37500, utils.TransferTypeBuy, "PAY-002", "BUYER", "", "",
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
