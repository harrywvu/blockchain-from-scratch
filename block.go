package main

import (
	"bytes"
	"crypto/sha256"
	"strconv"
	"time"
)

type Block struct {
	Timestamp     int64
	Data          []byte // simple string data, but in real blockchain it can be more complex (transactions, etc.)
	Hash          []byte // the hash of the block, calculated from the data and previous block's hash
	PrevBlockHash []byte // the hash of the previous block in the chain, used to link blocks together
}

func (b *Block) SetHash() {
	timestamp := []byte(strconv.FormatInt(b.Timestamp, 10))
	headers := bytes.Join([][]byte{b.PrevBlockHash, b.Data, timestamp}, []byte{})
	hash := sha256.Sum256(headers)
	b.Hash = hash[:]
}

// NewBlock creates and returns a Block
func NewBlock(data string, PrevBlockHash []byte) *Block {
	block := &Block{
		Timestamp:     time.Now().Unix(),
		Data:          []byte(data),
		PrevBlockHash: PrevBlockHash,
		Hash:          []byte{},
	}
	block.SetHash()
	return block
}

// NewGenesisBlock creates the first block in the blockchain
func NewGenesisBlock() *Block {
	return NewBlock("Genesis Block", []byte{}) // The genesis block is the first block in the blockchain, it has no previous block, so we use an empty byte slice for the previous hash
}
