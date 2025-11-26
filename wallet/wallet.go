package wallet

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/gob"
	"errors"
	"goblockchain/constcoe"
	"goblockchain/utils"
	"os"
)

type Wallet struct {
	PrivateKey ecdsa.PrivateKey
	PublicKey  []byte
}

func NewKeyPair() (ecdsa.PrivateKey, []byte) {
	curve := elliptic.P256()
	privateKey, err := ecdsa.GenerateKey(curve, rand.Reader)
	utils.Handler(err)
	publicKey := append(privateKey.PublicKey.X.Bytes(), privateKey.PublicKey.Y.Bytes()...)
	return *privateKey, publicKey
}
func NewWallet() *Wallet {
	privateKey, publicKey := NewKeyPair()
	wallet := Wallet{privateKey, publicKey}
	return &wallet
}
func (w *Wallet) Address() []byte {
	pubHash := utils.PublicKeyHash(w.PublicKey)
	return utils.PubHash2Address(pubHash)
}
func (w *Wallet) Save() {
	filename := constcoe.Wallets + string(w.Address()) + ".wlt"
	var content bytes.Buffer
	encoder := gob.NewEncoder(&content)
	err := encoder.Encode(w)
	utils.Handler(err)
	err = os.WriteFile(filename, content.Bytes(), 0644)
	utils.Handler(err)
}
func LoadWallet(address string) *Wallet {
	filename := constcoe.Wallets + string(address) + ".wlt"
	if !utils.FileExists(filename) {
		utils.Handler(errors.New("no wallet with such address"))
	}
	var w Wallet
	fileContent, err := os.ReadFile(filename)
	utils.Handler(err)
	decoder := gob.NewDecoder(bytes.NewBuffer(fileContent))
	err = decoder.Decode(&w)
	utils.Handler(err)
	return &w
}

// GobEncode 实现了 gob.GobEncoder 接口
// 作用：将私钥结构体转换为标准的 []byte 格式
func (w *Wallet) GobEncode() ([]byte, error) {
	// x509.MarshalECPrivateKey 是标准库中专门用于序列化 EC 私钥的函数
	// 它可以安全地将私钥结构体转换为一个可传输的字节切片
	keyBytes, err := x509.MarshalECPrivateKey(&w.PrivateKey)
	if err != nil {
		return nil, err
	}

	// 如果你的 Wallet 结构体中还有其他需要序列化的字段，
	// 你需要在这里将 keyBytes 和其他字段一起编码成一个 []byte，
	// 但通常只存私钥字节就够了。

	// 假设只存私钥字节：
	return keyBytes, nil
}

// GobDecode 实现了 gob.GobDecoder 接口
// 作用：从字节切片中恢复私钥结构体
func (w *Wallet) GobDecode(data []byte) error {
	// x509.ParseECPrivateKey 从标准 []byte 格式中解析出私钥结构体
	// 注意：这里的 data 就是 GobEncode 返回的 keyBytes
	privateKey, err := x509.ParseECPrivateKey(data)
	if err != nil {
		return err
	}

	// 将解析出的私钥赋值回 Wallet 结构体
	// 注意：ParseECPrivateKey 返回的是 *ecdsa.PrivateKey，需要解引用
	w.PrivateKey = *privateKey

	// 成功完成，返回 nil
	return nil
}
