package blockchain

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"github.com/dgraph-io/badger"
	"goblockchain/constcoe"
	"goblockchain/transaction"
	"goblockchain/utils"
	"runtime"
)

type BlockChain struct {
	LastHash []byte
	Database *badger.DB
}
type BlockChainIterator struct {
	CurrentHash []byte
	Database    *badger.DB
}

func InitBlockChain(address []byte) *BlockChain {
	var lastHash []byte
	if utils.FileExists(constcoe.BCFile) {
		fmt.Println("file exists")
		runtime.Goexit()
	}
	opts := badger.DefaultOptions(constcoe.BCPath)
	db, err := badger.Open(opts)
	utils.Handler(err)

	err = db.Update(func(txn *badger.Txn) error {
		genesis := GenesisBlock(address)
		fmt.Println("genesis created")
		err = txn.Set(genesis.Hash, genesis.Serialize())
		utils.Handler(err)
		err = txn.Set([]byte("lh"), genesis.Hash) //lastHash
		utils.Handler(err)
		err = txn.Set([]byte("ogprevhash"), genesis.PrevHash) //prevHash of original block
		utils.Handler(err)
		lastHash = genesis.Hash
		return err
	})
	utils.Handler(err)
	blockChain := BlockChain{lastHash, db}
	return &blockChain
}
func ContinueBlockChain() *BlockChain {
	if utils.FileExists(constcoe.BCFile) == false {
		fmt.Println("No blockchain found, please create one first")
		runtime.Goexit()
	}
	var lastHash []byte
	opts := badger.DefaultOptions(constcoe.BCPath)
	db, err := badger.Open(opts)
	utils.Handler(err)
	err = db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("lh"))
		utils.Handler(err)
		err = item.Value(func(val []byte) error {
			lastHash = val
			return nil
		})
		utils.Handler(err)
		return err
	})
	utils.Handler(err)
	chain := BlockChain{lastHash, db}
	return &chain
}
func (bc *BlockChain) AddBlock(newBlock *Block) {
	var lastHash []byte

	err := bc.Database.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("lh"))
		utils.Handler(err)
		err = item.Value(func(val []byte) error {
			lastHash = val
			return nil
		})
		utils.Handler(err)

		return err
	})
	utils.Handler(err)
	if !bytes.Equal(newBlock.PrevHash, lastHash) {
		fmt.Println("This block is out of age")
		runtime.Goexit()
	}
	err = bc.Database.Update(func(txn *badger.Txn) error {
		err = txn.Set(newBlock.Hash, newBlock.Serialize())
		utils.Handler(err)
		err = txn.Set([]byte("lh"), newBlock.Hash)
		bc.LastHash = newBlock.Hash
		return err
	})
	utils.Handler(err)
}

func (bc *BlockChain) Iterator() *BlockChainIterator {
	iterator := &BlockChainIterator{bc.LastHash, bc.Database}
	return iterator
}
func (iterator *BlockChainIterator) Next() *Block {
	var block *Block
	err := iterator.Database.View(func(txn *badger.Txn) error {
		item, err := txn.Get(iterator.CurrentHash)
		utils.Handler(err)
		err = item.Value(func(val []byte) error {
			block = DeserialzeBlock(val)
			return nil
		})
		utils.Handler(err)
		return err
	})
	utils.Handler(err)
	iterator.CurrentHash = block.PrevHash
	return block
}
func (bc *BlockChain) BackOgPrevHash() []byte {
	var ogprevhash []byte
	err := bc.Database.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("ogprevhash"))
		utils.Handler(err)

		err = item.Value(func(val []byte) error {
			ogprevhash = val
			return nil
		})

		utils.Handler(err)
		return err
	})
	utils.Handler(err)

	return ogprevhash
}

func (bc *BlockChain) FindUnspentTransactions(address []byte) []transaction.Transaction {
	var unspentTxs []transaction.Transaction
	spentTx := make(map[string][]int)
	iter := bc.Iterator()

all:
	for {
		block := iter.Next()

		for _, tx := range block.Transactions {
			txID := hex.EncodeToString(tx.ID)
		IterOutputs:
			for outIdx, out := range tx.Outputs {
				if spentTx[txID] == nil {
					for _, spentIdx := range spentTx[txID] {
						if spentIdx == outIdx {
							continue IterOutputs
						}
					}
					if out.ToAddressRight(address) {
						unspentTxs = append(unspentTxs, *tx)
					}
				}
			}
			if !tx.IsBase() {
				for _, in := range tx.Inputs {
					if in.FromAddressRight(address) {
						inTxID := hex.EncodeToString(in.TxID)
						spentTx[inTxID] = append(spentTx[inTxID], in.OutIdx)
					}
				}
			}
		}
		if bytes.Equal(block.PrevHash, bc.BackOgPrevHash()) {
			break all
		}

	}
	return unspentTxs
}
func (bc *BlockChain) FindUTXOs(address []byte) (int, map[string]int) {
	unspentOuts := make(map[string]int)
	unspentTxs := bc.FindUnspentTransactions(address)
	accumulated := 0

work:
	for _, tx := range unspentTxs {
		txID := hex.EncodeToString(tx.ID)
		for outIdx, out := range tx.Outputs {
			if out.ToAddressRight(address) {
				accumulated += out.Value
				unspentOuts[txID] = outIdx
				continue work
			}
		}
	}
	return accumulated, unspentOuts
}
func (bc *BlockChain) FindSpendableOutputs(address []byte, amount int) (int, map[string]int) {
	unspentOuts := make(map[string]int)
	unspentTxs := bc.FindUnspentTransactions(address)
	accumulated := 0

Work:
	for _, tx := range unspentTxs {
		txID := hex.EncodeToString(tx.ID)
		for outIdx, out := range tx.Outputs {
			if out.ToAddressRight(address) && accumulated < amount {
				accumulated += out.Value
				unspentOuts[txID] = outIdx
				if accumulated >= amount {
					break Work
				}
				continue Work // one transaction can only have one output referred to adderss
			}
		}
	}
	return accumulated, unspentOuts
}
func (bc *BlockChain) CreateTransaction(from, to []byte, amount int) (*transaction.Transaction, bool) {
	var outputs []transaction.TxOutput
	var inputs []transaction.TxInput
	acc, validOutputs := bc.FindSpendableOutputs(from, amount)

	if acc < amount {
		fmt.Println("no enough amount")
		return &transaction.Transaction{}, false
	}
	for txid, outidx := range validOutputs {
		txID, err := hex.DecodeString(txid)
		utils.Handler(err)
		input := transaction.TxInput{txID, outidx, from}
		inputs = append(inputs, input)
	}
	outputs = append(outputs, transaction.TxOutput{amount, to})
	if acc > amount {
		outputs = append(outputs, transaction.TxOutput{acc - amount, from})
	}
	tx := transaction.Transaction{nil, inputs, outputs}
	tx.SetID()
	return &tx, true
}
