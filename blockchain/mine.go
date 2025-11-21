package blockchain

import (
	"fmt"
	"goblockchain/utils"
)

func (bc *BlockChain) RunMine() {
	transactionPool := CreateTransactionPool()
	candidateBlock := CreateBlock(bc.LastHash, transactionPool.PubTx)

	if candidateBlock.ValidatePoW() {
		bc.AddBlock(candidateBlock)
		err := RemoveTransactionPoolFile()
		utils.Handler(err)
		return
	} else {
		fmt.Println("invalid nonce")
		return
	}
}
