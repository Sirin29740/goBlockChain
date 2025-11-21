package blockchain

import (
	"bytes"
	"encoding/gob"
	"goblockchain/constcoe"
	"goblockchain/transaction"
	"goblockchain/utils"
	"os"
)

type TransactionPool struct {
	PubTx []*transaction.Transaction
}

func (tp *TransactionPool) AddTransaction(tx *transaction.Transaction) {
	tp.PubTx = append(tp.PubTx, tx)
}
func (tp *TransactionPool) SaveFile() {
	var content bytes.Buffer
	encode := gob.NewEncoder(&content)
	err := encode.Encode(tp)
	utils.Handler(err)
	err = os.WriteFile(constcoe.TransactionPoolFile, content.Bytes(), 0644)
	utils.Handler(err)
}
func (tp *TransactionPool) LoadFile() error {
	if !utils.FileExists(constcoe.TransactionPoolFile) {
		return nil
	}
	var transactionPool TransactionPool
	file, err := os.ReadFile(constcoe.TransactionPoolFile)
	if err != nil {
		return err
	}
	decoder := gob.NewDecoder(bytes.NewBuffer(file))
	err = decoder.Decode(&transactionPool)
	if err != nil {
		return err
	}
	tp.PubTx = transactionPool.PubTx
	return nil
}
func CreateTransactionPool() *TransactionPool {
	tp := &TransactionPool{}
	err := tp.LoadFile()
	utils.Handler(err)
	return tp
}
func RemoveTransactionPoolFile() error {
	err := os.Remove(constcoe.TransactionPoolFile)
	return err
}
