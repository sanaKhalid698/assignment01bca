package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

// block structure as per requirements
type block struct {
	Index        int
	Timestamp    string
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
}

// The chain storage
var Blockchain []block

// CalculateHash using SHA-256 and required concatenation
func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

// NewBlock exactly as requested in the assignment
func NewBlock(transaction string, nonce int, previousHash string) *block {
	newBlock := block{
		Index:        len(Blockchain),
		Timestamp:    time.Now().Format("2006-01-02 15:04:05"),
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
	}

	// Concatenation: transaction + nonce + previousHash + index + timestamp
	dataToHash := newBlock.Transaction +
		strconv.Itoa(newBlock.Nonce) +
		newBlock.PreviousHash +
		strconv.Itoa(newBlock.Index) +
		newBlock.Timestamp

	newBlock.Hash = CalculateHash(dataToHash)
	Blockchain = append(Blockchain, newBlock)
	return &newBlock
}

// ListBlocks prints all required fields in a nice format
func ListBlocks() {
	fmt.Println("\n--- BLOCKCHAIN DISPLAY ---")
	for _, b := range Blockchain {
		fmt.Printf("Index:         %d\n", b.Index)
		fmt.Printf("Timestamp:     %s\n", b.Timestamp)
		fmt.Printf("Transaction:   %s\n", b.Transaction)
		fmt.Printf("Nonce:         %d\n", b.Nonce)
		fmt.Printf("Previous Hash: %s\n", b.PreviousHash)
		fmt.Printf("Current Hash:  %s\n", b.Hash)
		fmt.Println("--------------------------------------------------")
	}
}

// ChangeBlock to demonstrate tampering
func ChangeBlock(index int, newTransaction string) {
	if index >= 0 && index < len(Blockchain) {
		Blockchain[index].Transaction = newTransaction
	}
}

// VerifyChain checks for link breaks or data changes
func VerifyChain() {
	isValid := true
	for i := 1; i < len(Blockchain); i++ {
		curr := Blockchain[i]
		prev := Blockchain[i-1]

		// Check link integrity
		if curr.PreviousHash != prev.Hash {
			isValid = false
		}

		// Re-calculate hash to check data integrity
		dataToHash := curr.Transaction +
			strconv.Itoa(curr.Nonce) +
			curr.PreviousHash +
			strconv.Itoa(curr.Index) +
			curr.Timestamp

		if curr.Hash != CalculateHash(dataToHash) {
			isValid = false
		}
	}

	if isValid {
		fmt.Println("Chain Verification: SUCCESS (Chain is intact)")
	} else {
		fmt.Println("Chain Verification: FAILURE (Tampering detected!)")
	}
}
