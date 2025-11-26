package utils

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"github.com/mr-tron/base58"
	"goblockchain/constcoe"
	"golang.org/x/crypto/ripemd160"
	"log"
	"os"
)

func Handler(err error) {
	if err != nil {
		log.Panic(err)
	}
}

func ToHexInt(num int64) []byte {
	buff := new(bytes.Buffer)
	err := binary.Write(buff, binary.BigEndian, num)
	Handler(err)
	return buff.Bytes()
}
func FileExists(fileAddr string) bool {
	_, err := os.Stat(fileAddr)
	if os.IsNotExist(err) {
		return false
	}
	return true
}
func PublicKeyHash(publicKey []byte) []byte {
	publicKeyHash := sha256.Sum256(publicKey)
	hasher := ripemd160.New()
	_, err := hasher.Write(publicKeyHash[:])
	Handler(err)
	return hasher.Sum(nil)
}
func CheckSum(ripeMdHash []byte) []byte {
	firstHash := sha256.Sum256(ripeMdHash)
	secondHash := sha256.Sum256(firstHash[:])
	return secondHash[:constcoe.ChecksumLength]
}
func Base58Encode(input []byte) []byte {
	encode := base58.Encode(input)
	return []byte(encode)
}
func Base58Decode(input []byte) []byte {
	decode, err := base58.Decode(string(input))
	Handler(err)
	return decode
}
func PubHash2Address(pubHash []byte) []byte {
	netHash := append([]byte{constcoe.NetworkVersion}, pubHash...)
	checkSum := CheckSum(netHash)
	finalHash := append(netHash, checkSum...)
	address := Base58Encode(finalHash)
	return address
}
func Address2PubHash(address []byte) []byte {
	pubKeyHash := Base58Decode(address)
	pubKeyHash = pubKeyHash[1 : len(pubKeyHash)-constcoe.ChecksumLength]
	return pubKeyHash
}
