package main

import (
	"fmt"

	"github.com/sanaKhalid698/assignment01bca/assignment01bca"
)

func main() {
	fmt.Println("Starting Blockchain Assignment Demo...")

	// 1. Personalized Genesis Block (Roll: 955, Nonce: 9+5+5=19)
	assignment01bca.NewBlock("Genesis Block - 955", 19, "0")

	// 2. Tamper Demonstration Requirement: Create at least 3 blocks
	assignment01bca.NewBlock("Alice to Bob - 955", 100, assignment01bca.Blockchain[0].Hash)
	assignment01bca.NewBlock("Bob to Charlie", 200, assignment01bca.Blockchain[1].Hash)
	assignment01bca.NewBlock("Charlie to Dave", 300, assignment01bca.Blockchain[2].Hash)

	// 3. Print the blockchain
	assignment01bca.ListBlocks()

	// 4. Verify the blockchain (Initial check)
	fmt.Println("Run 1: Verifying original chain...")
	assignment01bca.VerifyChain()

	// 5. Tamper with Block 1 using ChangeBlock()
	fmt.Println("\nAction: Tampering with Block 1...")
	assignment01bca.ChangeBlock(1, "Hacker to Alice - 955")

	// 6. Run VerifyChain() again to show failure
	fmt.Println("Run 2: Verifying chain after tampering...")
	assignment01bca.VerifyChain()
}
