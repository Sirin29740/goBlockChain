package blockchain

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"goblockchain/transaction"
	"goblockchain/utils"
	"time"
)

type Block struct {
	Timestamp    int64
	PrevHash     []byte
	Hash         []byte
	Target       []byte
	Nonce        int64
	Transactions []*transaction.Transaction
}

func (b *Block) SetHash() {
	information := bytes.Join([][]byte{utils.ToHexInt(b.Timestamp), b.PrevHash, b.Target, utils.ToHexInt(b.Nonce), b.BackTransactionSummary()}, []byte{})
	hash := sha256.Sum256(information)
	b.Hash = hash[:]
}
func CreateBlock(prevHash []byte, txs []*transaction.Transaction) *Block {
	block := &Block{time.Now().Unix(), prevHash, []byte{}, []byte{}, 0, txs}
	block.Target = block.GetTarget()
	block.Nonce = block.FindNonce()
	block.SetHash()
	return block
}
func GenesisBlock(address []byte) *Block {
	tx := transaction.BaseTx(address)
	genesis := CreateBlock([]byte("genesis block!"), []*transaction.Transaction{tx})
	genesis.SetHash()
	return genesis
}
func (b *Block) BackTransactionSummary() []byte {
	txIDs := make([][]byte, 0)
	for _, tx := range b.Transactions {
		txIDs = append(txIDs, tx.ID)
	}
	return bytes.Join(txIDs, []byte{})
}
func (b *Block) Serialize() []byte {
	var res bytes.Buffer
	encoder := gob.NewEncoder(&res)
	err := encoder.Encode(b)
	utils.Handler(err)
	return res.Bytes()
}
func DeserialzeBlock(data []byte) *Block {
	var block Block
	decoder := gob.NewDecoder(bytes.NewReader(data))
	err := decoder.Decode(&block)
	utils.Handler(err)
	return &block
}
