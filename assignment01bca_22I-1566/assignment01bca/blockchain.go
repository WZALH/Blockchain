package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

type Block struct {
	
	Index        int
	Transaction  string
	Nonce        int
	
	PreviousHash string
	Timestamp    string
	Hash         string
}

type Blockchain struct {
	
	Blocks []*Block
}

func CalculateHash(stringToHash string) string {
	
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

func NewBlock(transaction string, nonce int, previousHash string) *Block {
	
	const readableTimeLayout = "January 2, 2006 at 3:04:05 PM (MST, UTC-07:00)"

	return &Block{
		Transaction:  transaction,
		Nonce:        nonce,
		
		PreviousHash: previousHash,
		Timestamp:    time.Now().Format(readableTimeLayout),
	}
}

func (b *Block) createHash() string {
	
	toHash := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + b.Timestamp
	return CalculateHash(toHash)
}

func NewBlockchain(genesisTransaction string, genesisNonce int) *Blockchain {
	
	genesis := NewBlock(genesisTransaction, genesisNonce, "0")
	genesis.Index = 0
	genesis.Hash = genesis.createHash()

	return &Blockchain{Blocks: []*Block{genesis}}
}

func (bc *Blockchain) AddBlock(transaction string, nonce int) {
	prev := bc.Blocks[len(bc.Blocks)-1]
	newBlock := NewBlock(transaction, nonce, prev.Hash)
	newBlock.Index = len(bc.Blocks)
	
	newBlock.Hash = newBlock.createHash()
	bc.Blocks = append(bc.Blocks, newBlock)
}

func (bc *Blockchain) ListBlocks() {
	
	fmt.Println("\n Blockchain      ")
	fmt.Println("----------------------------------------------------------------------------------")
	fmt.Println()
	
	for i := 0; i < len(bc.Blocks); i++ {
		b := bc.Blocks[i]
		fmt.Printf("Block #%d\n", b.Index)
		fmt.Printf("  Transaction : %s\n", b.Transaction)
		fmt.Printf("  Nonce       : %d\n", b.Nonce)
		fmt.Printf("  PreviousHash: %s\n", b.PreviousHash)
		fmt.Printf("  Hash        : %s\n", b.Hash)
		fmt.Printf("  Timestamp   : %s\n", b.Timestamp)
		fmt.Println()
	}
}

func (bc *Blockchain) ChangeBlock(index int, newTransaction string) {
	
	if index < 0 || index >= len(bc.Blocks) {
		
		fmt.Println("ChangeBlock: invalid block index")
		return
	}

	oldTransaction := bc.Blocks[index].Transaction
	oldHash := bc.Blocks[index].Hash

	bc.Blocks[index].Transaction = newTransaction
	bc.Blocks[index].Hash = bc.Blocks[index].createHash()

	fmt.Printf("\nTampered Block #%d details:\n", index)
	fmt.Printf("  Old Transaction: %s\n", oldTransaction)
	fmt.Printf("  New Transaction: %s\n", bc.Blocks[index].Transaction)
	
	fmt.Printf("  Old Hash       : %s\n", oldHash)
	fmt.Printf("  New Hash       : %s\n", bc.Blocks[index].Hash)
}

func (bc *Blockchain) VerifyChain() bool {
	for i := 0; i < len(bc.Blocks); i++ {
		current := bc.Blocks[i]
		expectedHash := current.createHash()
		
		if current.Hash != expectedHash {
			
			fmt.Printf("Verification failed at block %d: invalid hash\n", i)
			return false
		}

		if i == 0 {
			if current.PreviousHash != "0" {
				
				fmt.Println("Verification failed at genesis block: previous hash must be 0")
				return false
			}
			continue
		}

		prev := bc.Blocks[i-1]
		if current.PreviousHash != prev.Hash {
			
			fmt.Printf("Verification failed at block %d: previous hash mismatch\n", i)
			return false
		}
	}

	fmt.Println("Blockchain verified successfully.")
	return true
}
