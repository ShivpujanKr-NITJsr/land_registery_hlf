package main

import (
	"log"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/land-registry/chaincode/contracts"
)

func main() {
	stateContract := contracts.NewStateContract()
	operatorContract := contracts.NewOperatorContract()

	chaincode, err := contractapi.NewChaincode(stateContract, operatorContract)
	if err != nil {
		log.Panicf("error creating land-registry chaincode: %v", err)
	}

	if err := chaincode.Start(); err != nil {
		log.Panicf("error starting land-registry chaincode: %v", err)
	}
}
